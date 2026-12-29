package value

import (
	"errors"
	"net"
)

var ErrNotPostgres = errors.New("PostgreSQL への接続の項目ではありません")

// PostgresUser is the database user of a db:postgres item, and where it signs in.
type PostgresUser struct{ host, port, database, name, sslMode string }

func NewPostgresUser(kind ItemKind, attributes Attributes) (PostgresUser, error) {
	if kind != ItemKindPostgres {
		return PostgresUser{}, ErrNotPostgres
	}
	fields := attributes.Map()
	return PostgresUser{
		host: fields["host"], port: fields["port"], database: fields["database"], name: fields["username"], sslMode: fields["sslmode"],
	}, nil
}

func (u PostgresUser) Host() string     { return u.host }
func (u PostgresUser) Port() string     { return u.port }
func (u PostgresUser) Database() string { return u.database }
func (u PostgresUser) Name() string     { return u.name }
func (u PostgresUser) SSLMode() string  { return u.sslMode }

// Address is host:port.
func (u PostgresUser) Address() string { return net.JoinHostPort(u.host, u.port) }

const postgresPasswordField = "password"

// NewPostgresPassword is the secret of a db:postgres item.
func NewPostgresPassword(password string) (SecretFields, error) {
	return NewSecretFields(map[string]string{postgresPasswordField: password})
}

// RevealPostgresPassword is for signing in to the database.
func (s SecretFields) RevealPostgresPassword() string { return s.Reveal()[postgresPasswordField] }
