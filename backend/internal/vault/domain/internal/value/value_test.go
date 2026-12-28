package value

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestSecretFieldsNeverShow(t *testing.T) {
	s, err := NewSecretFields(map[string]string{"password": "s3cret"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(struct{ S SecretFields }{s})
	var log strings.Builder
	slog.New(slog.NewTextHandler(&log, nil)).Info("x", "s", s)
	for _, shown := range []string{fmt.Sprint(s), fmt.Sprintf("%#v", s), string(b), log.String()} {
		if strings.Contains(shown, "s3cret") {
			t.Errorf("shown: %s", shown)
		}
	}
	// validation.Violations never carry the value.
	_, err = NewSecretFields(map[string]string{"Bad": "s3cret"})
	if err == nil || strings.Contains(fmt.Sprintf("%+v", err), "s3cret") {
		t.Errorf("error = %+v", err)
	}
}

func TestAttributesCompareByContent(t *testing.T) {
	a, _ := NewAttributes(map[string]string{"user": "app", "host": "db"})
	b, _ := NewAttributes(map[string]string{"host": "db", "user": "app"})
	// jsonb orders keys by length first
	if a != b || RestoreAttributes(`{"user": "app", "host": "db"}`) != a {
		t.Errorf("%s != %s", a.JSON(), b.JSON())
	}
}

func TestParseRefusesUnknownValues(t *testing.T) {
	if _, err := ParseUsage("mediated"); err != nil {
		t.Error(err)
	}
	if _, err := ParseStatus("deleted"); err != ErrUnknownStatus {
		t.Errorf("status: %v", err)
	}
	if _, err := ParseItemKind("ssh:connection"); err != ErrUnknownItemKind {
		t.Errorf("kind: %v", err)
	}
}

func TestItemID(t *testing.T) {
	for s, ok := range map[string]bool{"secret-AbC12345": true, "secret-": false, "api-12345678": false, "secret-a_b": false} {
		if _, err := NewItemID(s); (err == nil) != ok {
			t.Errorf("%q: %v", s, err)
		}
	}
}

func TestKindsListTheirFields(t *testing.T) {
	kinds := ItemKinds()
	if len(kinds) != 5 || kinds[0] != ItemKindGeneric || !kinds[0].TakesAnyFields() || kinds[0].AttributeFields() != nil {
		t.Fatalf("kinds = %v", kinds)
	}
	var names []string
	for _, f := range ItemKindPostgres.AttributeFields() {
		names = append(names, f.Name()+"="+f.Initial()+":"+f.Format().String())
	}
	if got := strings.Join(names, " "); got != "host=:text port=5432:port database=:text username=:text sslmode=verify-full:text" {
		t.Errorf("attributes = %s", got)
	}
	if secrets := ItemKindPostgres.SecretFields(); len(secrets) != 1 || secrets[0].Name() != "password" || secrets[0].Options() != nil {
		t.Errorf("secrets = %v", secrets)
	}
	// Every initial value passes the checks of its field.
	for _, kind := range kinds {
		for _, f := range append(kind.AttributeFields(), kind.SecretFields()...) {
			if _, err := f.canonical(f.Initial()); f.Initial() != "" && err != nil {
				t.Errorf("%s.%s: initial %q is refused", kind, f.Name(), f.Initial())
			}
		}
	}
}
