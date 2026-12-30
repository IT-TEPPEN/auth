// Package downstream has secrets replaced where they are used (ADR-016 §9).
package downstream

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/outbound"
	"github.com/IT-TEPPEN/auth/internal/vault/app"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

const (
	connectTimeout = 5 * time.Second
	// maxAttempts to change a role: each one refused means that another session's change went through.
	maxAttempts = 10
)

// PostgresPasswords connects only where platform/outbound allows. Only the log says why it failed: the
// person who asked could learn about the network from it.
type PostgresPasswords struct {
	dialer *net.Dialer
	// roots are the CAs a server's certificate may come from, for the sslmodes that check it.
	roots *x509.CertPool
}

var _ app.PostgresPasswordPort = (*PostgresPasswords)(nil)

// NewPostgresPasswords: loopback allows databases on the auth app's own host, for development.
func NewPostgresPasswords(loopback bool) *PostgresPasswords {
	return &PostgresPasswords{dialer: outbound.NewDialer(loopback), roots: rootsWithRDS()}
}

// rdsRoots are the CAs of Amazon RDS, which systems do not have. AWS publishes the file, and adds to it:
// https://truststore.pki.rds.amazonaws.com/global/global-bundle.pem
//
//go:embed rds-global-bundle.pem
var rdsRoots []byte

func rootsWithRDS() *x509.CertPool {
	roots, err := x509.SystemCertPool()
	if err != nil {
		roots = x509.NewCertPool()
	}
	roots.AppendCertsFromPEM(rdsRoots)
	return roots
}

func (p *PostgresPasswords) ChangePassword(ctx context.Context, user domain.PostgresUser, current, next domain.SecretFields) (err error) {
	defer derrors.Wrap(&err, "vault.PostgresPasswords.ChangePassword")
	return p.signedIn(ctx, user, current, func(conn *pgx.Conn) error {
		var name, encryption string
		if err := conn.QueryRow(ctx, `SELECT session_user, current_setting('password_encryption')`).Scan(&name, &encryption); err != nil {
			return err
		}
		verifier, err := verifierOf(name, next.RevealPostgresPassword(), encryption)
		if err != nil {
			return err
		}
		// ALTER ROLE takes no parameters; a verifier has no character to escape.
		alter := `ALTER ROLE SESSION_USER PASSWORD '` + verifier + `'`
		for range maxAttempts {
			if _, err = conn.Exec(ctx, alter); !changedMeanwhile(err) {
				break
			}
		}
		return err
	})
}

// changedMeanwhile: the server refuses, instead of queueing, a change of a role that another session
// has just changed. It has no code of its own for this, and does not translate the message.
func changedMeanwhile(err error) bool {
	var refused *pgconn.PgError
	return errors.As(err, &refused) && refused.Code == "XX000" && refused.Message == "tuple concurrently updated"
}

func (p *PostgresPasswords) PasswordExpiresAt(ctx context.Context, user domain.PostgresUser, password domain.SecretFields) (at *time.Time, err error) {
	defer derrors.Wrap(&err, "vault.PostgresPasswords.PasswordExpiresAt")
	err = p.signedIn(ctx, user, password, func(conn *pgx.Conn) error {
		return conn.QueryRow(ctx, `
			SELECT CASE WHEN isfinite(rolvaliduntil) THEN rolvaliduntil END FROM pg_roles WHERE rolname = session_user`).Scan(&at)
	})
	return at, err
}

func (p *PostgresPasswords) signedIn(ctx context.Context, user domain.PostgresUser, password domain.SecretFields, do func(*pgx.Conn) error) (err error) {
	defer func() {
		if err != nil {
			slog.WarnContext(ctx, "DB のパスワードを入れ替えられません", slog.String("downstream", user.Address()), slog.Any("error", err))
		}
	}()
	config, err := pgx.ParseConfig(connString(user, password))
	if err != nil {
		return fmt.Errorf("%w: %w", app.ErrDownstreamUnreachable, err)
	}
	config.DialFunc = p.dialer.DialContext
	config.ConnectTimeout = connectTimeout
	if config.TLSConfig != nil {
		config.TLSConfig.RootCAs = p.roots
	}
	for _, fallback := range config.Fallbacks {
		if fallback.TLSConfig != nil {
			fallback.TLSConfig.RootCAs = p.roots
		}
	}
	conn, err := pgx.ConnectConfig(ctx, config)
	var refused *pgconn.PgError
	switch {
	// Class 28: the password, the user or where it signs in from is refused.
	case errors.As(err, &refused) && strings.HasPrefix(refused.Code, "28"):
		return fmt.Errorf("%w: %w", app.ErrDownstreamSignInRefused, err)
	case err != nil:
		return fmt.Errorf("%w: %w", app.ErrDownstreamUnreachable, err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	return do(conn)
}

func connString(user domain.PostgresUser, password domain.SecretFields) string {
	quote := strings.NewReplacer(`\`, `\\`, `'`, `\'`)
	var b strings.Builder
	for _, setting := range [][2]string{
		{"host", user.Host()}, {"port", user.Port()}, {"dbname", user.Database()}, {"user", user.Name()},
		{"password", password.RevealPostgresPassword()}, {"sslmode", user.SSLMode()}, {"application_name", "auth"},
	} {
		b.WriteString(setting[0] + `='` + quote.Replace(setting[1]) + `' `)
	}
	return b.String()
}

// verifierOf is what the server would keep of the password, as libpq's PQencryptPasswordConn makes it:
// sent instead of the password, which would stay in the server's log.
func verifierOf(user, password, encryption string) (string, error) {
	if encryption != "scram-sha-256" {
		sum := md5.Sum([]byte(password + user))
		return "md5" + hex.EncodeToString(sum[:]), nil
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	return scramVerifier(password, salt, 4096)
}

// scramVerifier (RFC 5803) takes ASCII passwords only, as others would need SASLprep.
func scramVerifier(password string, salt []byte, iterations int) (string, error) {
	salted, err := pbkdf2.Key(sha256.New, password, salt, iterations, sha256.Size)
	if err != nil {
		return "", err
	}
	stored := sha256.Sum256(sign(salted, "Client Key"))
	encode := base64.StdEncoding.EncodeToString
	return fmt.Sprintf("SCRAM-SHA-256$%d:%s$%s:%s", iterations, encode(salt), encode(stored[:]), encode(sign(salted, "Server Key"))), nil
}

func sign(key []byte, message string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(message))
	return mac.Sum(nil)
}
