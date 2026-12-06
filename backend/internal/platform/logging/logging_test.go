package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestParseFormat(t *testing.T) {
	for in, want := range map[string]Format{"": Text, "text": Text, "json": JSON} {
		if got, err := ParseFormat(in); err != nil || got != want {
			t.Errorf("ParseFormat(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := ParseFormat("JSON"); err == nil {
		t.Error("ParseFormat(\"JSON\") succeeded; want an error")
	}
}

func TestRequestValues(t *testing.T) {
	var out bytes.Buffer
	log := New(&out, JSON)

	log.InfoContext(context.Background(), "outside")
	ctx := StartRequest(context.Background(), "req-1", "trace-1")
	log.InfoContext(ctx, "before sign-in")
	SetActor(ctx, "user", "42")
	log.With("k", "v").InfoContext(ctx, "after sign-in")

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	want := []map[string]any{
		{"msg": "outside"},
		{"msg": "before sign-in", "request_id": "req-1", "trace_id": "trace-1"},
		{"msg": "after sign-in", "request_id": "req-1", "trace_id": "trace-1", "actor_type": "user", "actor_id": "42", "k": "v"},
	}
	for i, l := range lines {
		var got map[string]any
		if err := json.Unmarshal([]byte(l), &got); err != nil {
			t.Fatal(err)
		}
		for _, k := range []string{"time", "level"} {
			delete(got, k)
		}
		if len(got) != len(want[i]) {
			t.Errorf("line %d = %v, want %v", i, got, want[i])
			continue
		}
		for k, v := range want[i] {
			if got[k] != v {
				t.Errorf("line %d: %s = %v, want %v", i, k, got[k], v)
			}
		}
	}
	if RequestID(ctx) != "req-1" || RequestID(context.Background()) != "" {
		t.Error("RequestID")
	}
}
