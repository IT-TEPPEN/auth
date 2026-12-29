package teppenauth

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
)

func TestFollowsTheKeysOfTheAuthApp(t *testing.T) {
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	served, asked, down := []string{"k1"}, 0, false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked++
		if down {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		var set jose.JSONWebKeySet
		for _, id := range served {
			set.Keys = append(set.Keys, jose.JSONWebKey{Key: &private.PublicKey, KeyID: id, Algorithm: "RS256"})
		}
		_ = json.NewEncoder(w).Encode(set)
	}))
	defer server.Close()
	now := time.Now()
	keys := newIssuerKeys(server.URL)
	keys.now = func() time.Time { return now }

	steps := []struct {
		what      string
		after     time.Duration
		served    []string
		down      bool
		id        string
		found     bool
		err       error
		wantAsked int
	}{
		{"nothing is known yet", 0, []string{"k1"}, true, "k1", false, errNoKeys, 1},
		{"not asked again at once", 4 * time.Second, []string{"k1"}, false, "k1", false, errNoKeys, 1},
		{"asked again soon", time.Second, []string{"k1"}, false, "k1", true, nil, 2},
		{"a made-up key asks nothing", 0, []string{"k1"}, false, "made-up", false, nil, 2},
		{"a new key", time.Minute, []string{"k1", "k2"}, false, "k2", true, nil, 3},
		{"the keys hold while the auth app is down", 59 * time.Minute, nil, true, "k1", true, nil, 3},
		{"an unknown key then", 0, nil, true, "k3", false, nil, 4},
		{"but not for ever", time.Minute, nil, true, "k1", false, errNoKeys, 5},
		{"a key that was withdrawn", time.Minute, []string{"k2"}, false, "k1", false, nil, 6},
	}
	for _, step := range steps {
		now, served, down = now.Add(step.after), step.served, step.down
		key, err := keys.find(step.id)
		if (key != nil) != step.found || !errors.Is(err, step.err) || asked != step.wantAsked {
			t.Errorf("%s: key found %v, err %v, asked %d times", step.what, key != nil, err, asked)
		}
	}
}
