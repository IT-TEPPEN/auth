// Package audittest stands in for the audit context in the use case tests. The writer itself is
// tested in internal/audit/infra.
package audittest

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

type Log struct {
	mu     sync.Mutex
	events []audit.Event
}

// Record rejects an invalid event, as the writer does.
func (l *Log) Record(_ context.Context, e audit.Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, e)
	return nil
}

func (l *Log) Events() []audit.Event {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]audit.Event(nil), l.events...)
}

// Summary lists the events as "actor action target result reason", e.g.
// "user/1 sites:create sites/3 success".
func (l *Log) Summary() string {
	var out []string
	for _, e := range l.Events() {
		actor := string(e.Actor.Type)
		if e.Actor.ID != "" {
			actor += "/" + e.Actor.ID
		}
		target := "-"
		if e.Target != nil {
			target = e.Target.Type + "/" + e.Target.ID
		}
		out = append(out, strings.TrimSpace(fmt.Sprintf("%s %s %s %s %s", actor, e.Action, target, e.Result, e.Reason)))
	}
	return strings.Join(out, "\n")
}

// Details formats the details of each event, one per line, in the order recorded.
func (l *Log) Details() string {
	var out []string
	for _, e := range l.Events() {
		out = append(out, fmt.Sprint(e.Details))
	}
	return strings.Join(out, "\n")
}
