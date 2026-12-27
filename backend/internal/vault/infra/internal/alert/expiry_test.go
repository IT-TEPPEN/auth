package alert

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// The metric filters match these fields: keep them.
func TestExpiryAlertsAreLinesTheAlarmsCount(t *testing.T) {
	var out bytes.Buffer
	defer slog.SetDefault(slog.Default())
	slog.SetDefault(slog.New(slog.NewJSONHandler(&out, nil)))
	expiresAt := time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC)
	secrets, err := domain.NewSecretFields(map[string]string{"token": "s3cret-value"})
	if err != nil {
		t.Fatal(err)
	}
	values := domain.ItemValues{
		GroupID: domain.RestoreGroupID("group-a"), Kind: domain.ItemKindGeneric, Name: domain.RestoreItemName("API キー"),
		Usage: domain.UsageSystem, Secrets: secrets, ExpiresAt: &expiresAt,
	}
	id, _ := domain.NewItemID("secret-01")
	by, _ := domain.NewAccountID(7)
	item, err := domain.NewItem(id, values, by, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}

	alert := NewLogExpiryAlert()
	for _, c := range []struct {
		state domain.ExpiryState
		level string
	}{{domain.ExpiryExpiring, "WARN"}, {domain.ExpiryExpired, "ERROR"}} {
		out.Reset()
		if err := alert.Alert(context.Background(), item, c.state); err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(out.Bytes(), []byte("s3cret-value")) {
			t.Fatalf("the secret is written: %s", out.String())
		}
		var line map[string]any
		if err := json.Unmarshal(out.Bytes(), &line); err != nil {
			t.Fatal(err)
		}
		want := map[string]any{
			"level": c.level, "event": "secret_expiry", "expiry": c.state.String(), "item_id": item.ID().String(), "item_name": "API キー",
			"group_id": "group-a", "kind": "generic", "expires_at": "2027-01-20T00:00:00Z",
		}
		for k, v := range want {
			if line[k] != v {
				t.Errorf("%s: %s = %v, want %v", c.state, k, line[k], v)
			}
		}
	}
}
