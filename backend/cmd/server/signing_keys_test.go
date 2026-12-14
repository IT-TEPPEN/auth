package main

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
)

// unreadableKeys fails every read and counts them.
type unreadableKeys struct{ reads atomic.Int32 }

func (k *unreadableKeys) LoadKeyRing(context.Context, sessiondomain.KeyPurpose) (sessiondomain.KeyRing, error) {
	k.reads.Add(1)
	return sessiondomain.KeyRing{}, errors.New("unreadable")
}

func (k *unreadableKeys) Update(context.Context, sessiondomain.KeyPurpose, time.Time,
	func(*sessiondomain.KeyRing, sessiondomain.NewKeyPair) error) error {
	return errors.New("unreadable")
}

// The keys are checked at once, again after a failure, and no more once the server stops.
func TestKeepSigningKeysRepeatsUntilStopped(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	keys := &unreadableKeys{}
	keep := sessionapp.NewKeepSigningKeysUsecase(sessionapp.KeepSigningKeysDeps{SigningKeyRepository: keys})

	keepSigningKeys(ctx, keep, 5*time.Millisecond)
	if n := keys.reads.Load(); n != 1 {
		t.Fatalf("reads at start = %d, want 1", n)
	}
	deadline := time.Now().Add(5 * time.Second)
	for keys.reads.Load() < 3 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if n := keys.reads.Load(); n < 3 {
		t.Fatalf("reads = %d, want at least 3", n)
	}
	cancel()
	time.Sleep(20 * time.Millisecond)
	stopped := keys.reads.Load()
	time.Sleep(50 * time.Millisecond)
	if n := keys.reads.Load(); n != stopped {
		t.Errorf("reads after stop: %d, then %d", stopped, n)
	}
}
