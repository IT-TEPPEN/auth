package usecase

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

func validInput() RegisterItemInput {
	return RegisterItemInput{
		GroupID: "group-a", Kind: "generic", Name: "本番 DB", Tags: []string{"prod"}, Usage: "system",
		Attributes: map[string]string{"host": "db.internal"},
		Secrets:    map[string]string{"password": "s3cret"},
	}
}

func fields(err error) map[string]validation.Kind {
	out := map[string]validation.Kind{}
	if v, ok := err.(*validation.Error); ok {
		for _, f := range v.Fields {
			out[f.Field] = f.Kind
		}
	}
	return out
}

func TestValidateItem(t *testing.T) {
	values, err := validateItem(validInput())
	if err != nil {
		t.Fatal(err)
	}
	if values.Kind != domain.ItemKindGeneric || values.Usage != domain.UsageSystem || values.Attributes.Map()["host"] != "db.internal" ||
		values.Secrets.Reveal()["password"] != "s3cret" {
		t.Errorf("values = %+v", values)
	}
}

func TestValidateItemReportsEveryViolation(t *testing.T) {
	in := RegisterItemInput{
		GroupID: "", Kind: "gitlab:unknown", Name: "", Tags: []string{"a", "a", ""}, Usage: "anyone",
		Attributes: map[string]string{"Host": "x", "ok": strings.Repeat("あ", domain.AttributeValueMaxLength+1)},
		Secrets:    map[string]string{"password": "", "key": "\xff"},
	}
	_, err := validateItem(in)
	want := map[string]validation.Kind{
		"group_id": validation.KindInvalidFormat, "kind": validation.KindNotOneOf, "name": validation.KindTooShort,
		"tags.1": validation.KindDuplicate, "tags.2": validation.KindTooShort, "usage": validation.KindNotOneOf,
		"attributes.Host": validation.KindInvalidFormat, "attributes.ok": validation.KindTooLong,
		"secrets.password": validation.KindTooShort, "secrets.key": validation.KindInvalidFormat,
	}
	if got := fields(err); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("violations = %v\nwant %v", got, want)
	}
}

func TestSecretsNeedAFieldAndAreBounded(t *testing.T) {
	for _, tc := range []struct {
		name    string
		secrets map[string]string
		want    validation.Kind
	}{
		{"none", map[string]string{}, validation.KindTooShort},
		{"too big", map[string]string{"a": strings.Repeat("x", domain.SecretsMaxBytes), "b": "x"}, validation.KindTooLong},
	} {
		in := validInput()
		in.Secrets = tc.secrets
		_, err := validateItem(in)
		if got := fields(err)["secrets"]; got != tc.want {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}

func TestExpiresAtIsUTC(t *testing.T) {
	in := validInput()
	at := time.Date(2027, 1, 1, 9, 0, 0, 0, time.FixedZone("JST", 9*60*60))
	in.ExpiresAt = &at
	values, err := validateItem(in)
	if err != nil || values.ExpiresAt.Location() != time.UTC || !values.ExpiresAt.Equal(at) {
		t.Errorf("ExpiresAt = %v, %v", values.ExpiresAt, err)
	}
}

func postgresInput() RegisterItemInput {
	in := validInput()
	in.Kind = "db:postgres"
	in.Attributes = map[string]string{
		"host": "db.internal", "port": "5432", "database": "app", "username": "app", "sslmode": "verify-full",
	}
	return in
}

func TestPostgresItemsHaveTheirFields(t *testing.T) {
	values, err := validateItem(postgresInput())
	if err != nil || values.Kind != domain.ItemKindPostgres {
		t.Fatalf("validateItem = %v, %v", values.Kind, err)
	}
	for _, sslmode := range []string{"disable", "allow", "prefer", "require", "verify-ca", "verify-full"} {
		in := postgresInput()
		in.Attributes["sslmode"] = sslmode
		if _, err := validateItem(in); err != nil {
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
	_, err := validateItem(in)
	want := map[string]validation.Kind{
		"attributes.host": validation.KindTooShort, "attributes.database": validation.KindTooShort, "attributes.port": validation.KindInvalidFormat,
		"attributes.sslmode": validation.KindNotOneOf, "attributes.schema": validation.KindNotOneOf,
		"secrets.password": validation.KindTooShort, "secrets.token": validation.KindNotOneOf,
	}
	if got := fields(err); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
	for _, port := range []string{"0", "05432", "+5432", "54a", "65536"} {
		in := postgresInput()
		in.Attributes["port"] = port
		if got := fields(mustFail(t, in)); got["attributes.port"] != validation.KindInvalidFormat {
			t.Errorf("port %q: %v", port, got)
		}
	}
}

func mustFail(t *testing.T, in RegisterItemInput) error {
	t.Helper()
	_, err := validateItem(in)
	if err == nil {
		t.Fatal("validateItem accepted it")
	}
	return err
}

func gitlabInput() RegisterItemInput {
	in := validInput()
	in.Kind = "gitlab:project_token"
	in.Attributes = map[string]string{
		"url": "http://gitlab.internal:8080/gitlab", "project_id": "1234", "scopes": "self_rotate, read_api", "role": "Developer",
	}
	in.Secrets = map[string]string{"token": "glpat-x"}
	return in
}

func TestGitLabTokensHaveTheirFields(t *testing.T) {
	values, err := validateItem(gitlabInput())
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
	if _, err := validateItem(in); err != nil {
		t.Error(err)
	}
}

func TestGitLabTokensRefuseOtherValues(t *testing.T) {
	in := gitlabInput()
	in.Attributes["url"] = "ftp://gitlab.internal"
	in.Attributes["project_id"] = "teppen/auth"
	in.Attributes["scopes"] = "api,sudo"
	in.Attributes["role"] = "developer"
	_, err := validateItem(in)
	want := map[string]validation.Kind{
		"attributes.url": validation.KindInvalidFormat, "attributes.project_id": validation.KindInvalidFormat,
		"attributes.scopes": validation.KindNotOneOf, "attributes.role": validation.KindNotOneOf,
	}
	if got := fields(err); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
	for _, url := range []string{"https://", "https://user@gitlab.example.com", "https://gitlab.example.com/?a=b", "https://gitlab.example.com/#a", "gitlab.example.com"} {
		in := gitlabInput()
		in.Attributes["url"] = url
		if got := fields(mustFail(t, in)); got["attributes.url"] != validation.KindInvalidFormat {
			t.Errorf("url %q: %v", url, got)
		}
	}
	for scopes, kind := range map[string]validation.Kind{"api,api": validation.KindDuplicate, "api,": validation.KindNotOneOf} {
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
	_, err := validateItem(in)
	want := map[string]validation.Kind{"attributes.Host": validation.KindInvalidFormat, "secrets.password": validation.KindTooShort}
	if got := fields(err); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

const hostKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl"

func sshInput(kind string, secrets map[string]string) RegisterItemInput {
	in := validInput()
	in.Kind = kind
	in.Attributes = map[string]string{"host": "db1.internal", "port": "22", "username": "deploy", "host_key": hostKey + " root@db1"}
	in.Secrets = secrets
	return in
}

func TestSSHItemsKeepTheHostKeyWithoutItsComment(t *testing.T) {
	values, err := validateItem(sshInput("ssh:private_key", map[string]string{"private_key": "-----BEGIN OPENSSH PRIVATE KEY-----"}))
	if err != nil {
		t.Fatal(err)
	}
	if got := values.Attributes.Map()["host_key"]; got != hostKey {
		t.Errorf("host_key = %q", got)
	}
	if _, err := validateItem(sshInput("ssh:password", map[string]string{"password": "x"})); err != nil {
		t.Error(err)
	}
}

func TestSSHItemsRefuseOtherFields(t *testing.T) {
	in := sshInput("ssh:private_key", map[string]string{"password": "x"})
	in.Attributes["host_key"] = "db1.internal " + hostKey
	_, err := validateItem(in)
	want := map[string]validation.Kind{"attributes.host_key": validation.KindInvalidFormat, "secrets.private_key": validation.KindTooShort, "secrets.password": validation.KindNotOneOf}
	if got := fields(err); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}
