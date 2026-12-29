package downstream

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/vault/app"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

func TestVerifiers(t *testing.T) {
	got, err := verifierOf("user", "pencil", "md5")
	if want := "md520c46e3762c864548e296b33c3406aa9"; err != nil || got != want {
		t.Errorf("md5 = %s, %v", got, err)
	}
	// The exchange of RFC 7677, as PostgreSQL keeps it.
	salt := []byte{0x5b, 0x6d, 0x99, 0x68, 0x9d, 0x12, 0x35, 0x8e, 0xec, 0xa0, 0x4b, 0x14, 0x12, 0x36, 0xfa, 0x81}
	want := "SCRAM-SHA-256$4096:W22ZaJ0SNY7soEsUEjb6gQ==$WG5d8oPm3OtcPnkdi4Uo7BkeZkBFzpcXkuLmtbsT4qY=:wfPLwcE6nTWhTAmQ7tl2KeoiWGPlZqQxSrmfPwDl2dU="
	if got, err := scramVerifier("pencil", salt, 4096); err != nil || got != want {
		t.Errorf("scram = %s, %v", got, err)
	}
}

// What people typed stays one setting each.
func TestConnStringQuotes(t *testing.T) {
	attributes, err := domain.NewAttributes(map[string]string{
		"host": "db.internal", "port": "5432", "database": `a' host='evil`, "username": `u\' x`, "sslmode": "disable",
	})
	if err != nil {
		t.Fatal(err)
	}
	user, err := domain.NewPostgresUser(domain.ItemKindPostgres, attributes)
	if err != nil {
		t.Fatal(err)
	}
	password, err := domain.NewPostgresPassword(`p'\ sslmode=x`)
	if err != nil {
		t.Fatal(err)
	}
	config, err := pgx.ParseConfig(connString(user, password))
	if err != nil {
		t.Fatal(err)
	}
	if config.Host != "db.internal" || config.Database != `a' host='evil` || config.User != `u\' x` || config.Password != `p'\ sslmode=x` || len(config.Fallbacks) != 0 {
		t.Errorf("config: host %q, database %q, user %q", config.Host, config.Database, config.User)
	}
}

func TestTheCAsOfRDSAreKnown(t *testing.T) {
	roots, known := rootsWithRDS(), 0
	for rest := rdsRoots; ; known++ {
		var block *pem.Block
		if block, rest = pem.Decode(rest); block == nil {
			break
		}
		ca, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ca.Verify(x509.VerifyOptions{Roots: roots, CurrentTime: ca.NotBefore.Add(time.Hour)}); err != nil {
			t.Errorf("%s: %v", ca.Subject, err)
		}
	}
	if known == 0 {
		t.Error("no CA")
	}
}

// tlsServer answers as PostgreSQL does until TLS is set up, and tells whether it was.
func tlsServer(t *testing.T, name string) (address *net.TCPAddr, ca *x509.Certificate, accepted <-chan bool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"}, DNSNames: []string{name},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	if ca, err = x509.ParseCertificate(der); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	answers := make(chan bool, 10)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			request := make([]byte, 8) // SSLRequest
			_, _ = io.ReadFull(conn, request)
			_, _ = conn.Write([]byte("S"))
			server := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}})
			// The client sends its first message only to a server it accepts.
			_, err = server.Read(request)
			answers <- err == nil
			_ = conn.Close()
		}
	}()
	return listener.Addr().(*net.TCPAddr), ca, answers
}

func TestTheServersCertificateIsChecked(t *testing.T) {
	for _, tc := range []struct {
		sslMode, certified string
		known, want        bool
	}{
		{"verify-full", "localhost", true, true},
		{"verify-full", "localhost", false, false},
		{"verify-full", "other.internal", true, false},
		{"verify-ca", "other.internal", true, true},
		{"verify-ca", "localhost", false, false},
		{"require", "other.internal", false, true},
	} {
		address, ca, accepted := tlsServer(t, tc.certified)
		passwords := NewPostgresPasswords(true)
		if tc.known {
			passwords.roots.AddCert(ca)
		}
		attributes, err := domain.NewAttributes(map[string]string{
			"host": "localhost", "port": strconv.Itoa(address.Port), "database": "app", "username": "app", "sslmode": tc.sslMode,
		})
		if err != nil {
			t.Fatal(err)
		}
		user, _ := domain.NewPostgresUser(domain.ItemKindPostgres, attributes)
		password, _ := domain.NewPostgresPassword("x")
		if _, err := passwords.PasswordExpiresAt(context.Background(), user, password); !errors.Is(err, app.ErrDownstreamUnreachable) {
			t.Errorf("%+v: %v", tc, err)
		}
		if got := <-accepted; got != tc.want {
			t.Errorf("%+v: accepted = %v", tc, got)
		}
	}
}
