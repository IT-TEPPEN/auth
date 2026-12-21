package value

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func validInput() ItemInput {
	return ItemInput{
		GroupID: "group-a", Kind: "generic", Name: "本番 DB", Tags: []string{"prod"}, Usage: "system",
		Attributes: map[string]string{"host": "db.internal"},
		Secrets:    map[string]string{"password": "s3cret"},
	}
}

func fields(err error) map[string]Kind {
	out := map[string]Kind{}
	if v, ok := err.(*ValidationError); ok {
		for _, f := range v.Fields {
			out[f.Field] = f.Kind
		}
	}
	return out
}

func TestValidateItem(t *testing.T) {
	values, err := ValidateItem(validInput())
	if err != nil {
		t.Fatal(err)
	}
	if values.Kind != ItemKindGeneric || values.Usage != UsageSystem || values.Attributes.Map()["host"] != "db.internal" ||
		values.Secrets.Reveal()["password"] != "s3cret" {
		t.Errorf("values = %+v", values)
	}
}

func TestValidateItemReportsEveryViolation(t *testing.T) {
	in := ItemInput{
		GroupID: "", Kind: "gitlab:unknown", Name: "", Tags: []string{"a", "a", ""}, Usage: "anyone",
		Attributes: map[string]string{"Host": "x", "ok": strings.Repeat("あ", AttributeValueMaxLength+1)},
		Secrets:    map[string]string{"password": "", "key": "\xff"},
	}
	_, err := ValidateItem(in)
	want := map[string]Kind{
		"group_id": KindInvalidFormat, "kind": KindNotOneOf, "name": KindTooShort,
		"tags.1": KindDuplicate, "tags.2": KindTooShort, "usage": KindNotOneOf,
		"attributes.Host": KindInvalidFormat, "attributes.ok": KindTooLong,
		"secrets.password": KindTooShort, "secrets.key": KindInvalidFormat,
	}
	if got := fields(err); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("violations = %v\nwant %v", got, want)
	}
}

func TestSecretsNeedAFieldAndAreBounded(t *testing.T) {
	for _, tc := range []struct {
		name    string
		secrets map[string]string
		want    Kind
	}{
		{"none", map[string]string{}, KindTooShort},
		{"too big", map[string]string{"a": strings.Repeat("x", SecretsMaxBytes), "b": "x"}, KindTooLong},
	} {
		in := validInput()
		in.Secrets = tc.secrets
		_, err := ValidateItem(in)
		if got := fields(err)["secrets"]; got != tc.want {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}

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
	// Violations never carry the value.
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

func TestExpiresAtIsUTC(t *testing.T) {
	in := validInput()
	at := time.Date(2027, 1, 1, 9, 0, 0, 0, time.FixedZone("JST", 9*60*60))
	in.ExpiresAt = &at
	values, err := ValidateItem(in)
	if err != nil || values.ExpiresAt.Location() != time.UTC || !values.ExpiresAt.Equal(at) {
		t.Errorf("ExpiresAt = %v, %v", values.ExpiresAt, err)
	}
}

func postgresInput() ItemInput {
	in := validInput()
	in.Kind = "db:postgres"
	in.Attributes = map[string]string{
		"host": "db.internal", "port": "5432", "database": "app", "username": "app", "sslmode": "verify-full",
	}
	return in
}

func TestPostgresItemsHaveTheirFields(t *testing.T) {
	values, err := ValidateItem(postgresInput())
	if err != nil || values.Kind != ItemKindPostgres {
		t.Fatalf("ValidateItem = %v, %v", values.Kind, err)
	}
	for _, sslmode := range []string{"disable", "allow", "prefer", "require", "verify-ca", "verify-full"} {
		in := postgresInput()
		in.Attributes["sslmode"] = sslmode
		if _, err := ValidateItem(in); err != nil {
			t.Errorf("sslmode %s: %v", sslmode, err)
		}
	}
}

func TestPostgresItemsRefuseOtherFields(t *testing.T) {
	in := postgresInput()
	delete(in.Attributes, "host")
	in.Attributes["database"] = ""
	in.Attributes["port"] = "65536"
	in.Attributes["sslmode"] = "verify"
	in.Attributes["schema"] = "public"
	in.Secrets = map[string]string{"token": "s3cret"}
	_, err := ValidateItem(in)
	want := map[string]Kind{
		"attributes.host": KindTooShort, "attributes.database": KindTooShort, "attributes.port": KindInvalidFormat,
		"attributes.sslmode": KindNotOneOf, "attributes.schema": KindNotOneOf,
		"secrets.password": KindTooShort, "secrets.token": KindNotOneOf,
	}
	if got := fields(err); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
	for _, port := range []string{"0", "05432", "+5432", "54a", "65536"} {
		in := postgresInput()
		in.Attributes["port"] = port
		if got := fields(mustFail(t, in)); got["attributes.port"] != KindInvalidFormat {
			t.Errorf("port %q: %v", port, got)
		}
	}
}

func mustFail(t *testing.T, in ItemInput) error {
	t.Helper()
	_, err := ValidateItem(in)
	if err == nil {
		t.Fatal("ValidateItem accepted it")
	}
	return err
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

func gitlabInput() ItemInput {
	in := validInput()
	in.Kind = "gitlab:project_token"
	in.Attributes = map[string]string{
		"url": "http://gitlab.internal:8080/gitlab", "project_id": "1234", "scopes": "self_rotate, read_api", "role": "Developer",
	}
	in.Secrets = map[string]string{"token": "glpat-x"}
	return in
}

func TestGitLabTokensHaveTheirFields(t *testing.T) {
	values, err := ValidateItem(gitlabInput())
	if err != nil {
		t.Fatal(err)
	}
	// The scopes are kept in the order GitLab lists them; the path may be left out.
	if got := values.Attributes.Map(); got["scopes"] != "read_api,self_rotate" || len(got) != 4 {
		t.Errorf("attributes = %v", got)
	}
	in := gitlabInput()
	in.Attributes["project_path"] = "teppen/auth"
	in.Attributes["url"] = "https://gitlab.example.com"
	if _, err := ValidateItem(in); err != nil {
		t.Error(err)
	}
}

func TestGitLabTokensRefuseOtherValues(t *testing.T) {
	in := gitlabInput()
	in.Attributes["url"] = "ftp://gitlab.internal"
	in.Attributes["project_id"] = "teppen/auth"
	in.Attributes["scopes"] = "api,sudo"
	in.Attributes["role"] = "developer"
	_, err := ValidateItem(in)
	want := map[string]Kind{
		"attributes.url": KindInvalidFormat, "attributes.project_id": KindInvalidFormat,
		"attributes.scopes": KindNotOneOf, "attributes.role": KindNotOneOf,
	}
	if got := fields(err); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
	for _, url := range []string{"https://", "https://user@gitlab.example.com", "https://gitlab.example.com/?a=b", "https://gitlab.example.com/#a", "gitlab.example.com"} {
		in := gitlabInput()
		in.Attributes["url"] = url
		if got := fields(mustFail(t, in)); got["attributes.url"] != KindInvalidFormat {
			t.Errorf("url %q: %v", url, got)
		}
	}
	for scopes, kind := range map[string]Kind{"api,api": KindDuplicate, "api,": KindNotOneOf} {
		in := gitlabInput()
		in.Attributes["scopes"] = scopes
		if got := fields(mustFail(t, in)); got["attributes.scopes"] != kind {
			t.Errorf("scopes %q: %v", scopes, got)
		}
	}
}

func TestAKindChecksOnlyFields(t *testing.T) {
	in := postgresInput()
	in.Attributes["Host"] = "x"
	in.Secrets = map[string]string{"password": ""}
	_, err := ValidateItem(in)
	want := map[string]Kind{"attributes.Host": KindInvalidFormat, "secrets.password": KindTooShort}
	if got := fields(err); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

const hostKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl"

func sshInput(kind string, secrets map[string]string) ItemInput {
	in := validInput()
	in.Kind = kind
	in.Attributes = map[string]string{"host": "db1.internal", "port": "22", "username": "deploy", "host_key": hostKey + " root@db1"}
	in.Secrets = secrets
	return in
}

func TestSSHItemsKeepTheHostKeyWithoutItsComment(t *testing.T) {
	values, err := ValidateItem(sshInput("ssh:private_key", map[string]string{"private_key": "-----BEGIN OPENSSH PRIVATE KEY-----"}))
	if err != nil {
		t.Fatal(err)
	}
	if got := values.Attributes.Map()["host_key"]; got != hostKey {
		t.Errorf("host_key = %q", got)
	}
	if _, err := ValidateItem(sshInput("ssh:password", map[string]string{"password": "x"})); err != nil {
		t.Error(err)
	}
}

func TestSSHItemsRefuseOtherFields(t *testing.T) {
	in := sshInput("ssh:private_key", map[string]string{"password": "x"})
	in.Attributes["host_key"] = "db1.internal " + hostKey
	_, err := ValidateItem(in)
	want := map[string]Kind{"attributes.host_key": KindInvalidFormat, "secrets.private_key": KindTooShort, "secrets.password": KindNotOneOf}
	if got := fields(err); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}
