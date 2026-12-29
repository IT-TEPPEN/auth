package downstream

import (
	"testing"

	"github.com/jackc/pgx/v5"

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
