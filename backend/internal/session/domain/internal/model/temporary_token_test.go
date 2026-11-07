package model

import (
	"strings"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

func TestTemporaryToken(t *testing.T) {
	sec, err := value.NewTemporaryTokenSecret(strings.Repeat("a", value.TemporaryTokenSecretRandomLength))
	if err != nil || len(sec.String()) != 256 || !strings.HasPrefix(sec.String(), "TEMPORARY-TOKEN-") {
		t.Fatalf("secret %q, %v", sec.String(), err)
	}
	id, _ := value.NewSystemUserID("sysuser-abcd1234")
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tok, err := NewTemporaryToken(sec, id, now)
	if err != nil {
		t.Fatal(err)
	}
	if tok.ExpiresAt().Sub(now) != 5*time.Minute || tok.ID() != sec.Hash() || len(tok.ID().String()) != 64 {
		t.Errorf("token %+v", tok)
	}
	if _, err := NewTemporaryToken(value.TemporaryTokenSecret{}, id, now); err == nil {
		t.Error("an empty secret must be rejected")
	}
}
