package audit_test

import (
	"context"
	"errors"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/audit/audittest"
)

var errUnknown = errors.New("unknown event")

func eventOf(verb string) (audit.Event, error) {
	if verb == "unknown" {
		return audit.Event{}, errUnknown
	}
	return audit.Event{Actor: audit.SystemActor, Action: "widgets:" + verb, Result: audit.Success}, nil
}

func TestRecorderRecordsEachEventInOrder(t *testing.T) {
	log := &audittest.Log{}
	if err := audit.NewRecorder(log, eventOf).Record(t.Context(), "create", "update"); err != nil {
		t.Fatal(err)
	}
	if got, want := log.Summary(), "system widgets:create - success\nsystem widgets:update - success"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

type brokenLog struct{ err error }

func (l brokenLog) Record(context.Context, audit.Event) error { return l.err }

// The caller's transaction must roll back, so every failure has to reach it.
func TestRecorderReturnsFailures(t *testing.T) {
	if err := audit.NewRecorder(&audittest.Log{}, eventOf).Record(t.Context(), "unknown"); !errors.Is(err, errUnknown) {
		t.Errorf("unknown event: got %v", err)
	}
	broken := errors.New("broken")
	if err := audit.NewRecorder(brokenLog{broken}, eventOf).Record(t.Context(), "create"); !errors.Is(err, broken) {
		t.Errorf("broken log: got %v", err)
	}
}
