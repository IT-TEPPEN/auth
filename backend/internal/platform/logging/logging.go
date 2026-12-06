// Package logging builds the server's log/slog logger. Lines logged with a request's context also
// carry that request's ID, its trace ID and, once sign-in is checked, who made it (ADR-012).
package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"
)

type Format string

const (
	Text Format = "text"
	JSON Format = "json"
)

// ParseFormat reads LOG_FORMAT. Empty means text.
func ParseFormat(s string) (Format, error) {
	switch Format(s) {
	case "", Text:
		return Text, nil
	case JSON:
		return JSON, nil
	}
	return "", fmt.Errorf("LOG_FORMAT は text か json で指定してください（指定値: %q）", s)
}

func New(w io.Writer, f Format) *slog.Logger {
	var h slog.Handler
	if f == JSON {
		h = slog.NewJSONHandler(w, nil)
	} else {
		h = slog.NewTextHandler(w, nil)
	}
	return slog.New(requestHandler{h})
}

type requestKey struct{}

// request is shared by pointer so that the actor set by the sign-in check, deep in the handler
// chain, also reaches the request log written after the handlers return.
type request struct {
	id      string
	traceID string

	mu        sync.Mutex
	actorType string
	actorID   string
}

// StartRequest takes the request's own ID, which this server made, and the trace ID that links the
// calls across applications, which may come from the caller.
func StartRequest(ctx context.Context, id, traceID string) context.Context {
	return context.WithValue(ctx, requestKey{}, &request{id: id, traceID: traceID})
}

// RequestID is empty outside a request.
func RequestID(ctx context.Context) string {
	if r := requestOf(ctx); r != nil {
		return r.id
	}
	return ""
}

// SetActor does nothing outside a request. actorType is "user" or "system_user".
func SetActor(ctx context.Context, actorType, actorID string) {
	if r := requestOf(ctx); r != nil {
		r.mu.Lock()
		r.actorType, r.actorID = actorType, actorID
		r.mu.Unlock()
	}
}

func requestOf(ctx context.Context) *request {
	if ctx == nil {
		return nil
	}
	r, _ := ctx.Value(requestKey{}).(*request)
	return r
}

type requestHandler struct{ slog.Handler }

func (h requestHandler) Handle(ctx context.Context, rec slog.Record) error {
	if r := requestOf(ctx); r != nil {
		rec.AddAttrs(slog.String("request_id", r.id), slog.String("trace_id", r.traceID))
		r.mu.Lock()
		if r.actorID != "" {
			rec.AddAttrs(slog.String("actor_type", r.actorType), slog.String("actor_id", r.actorID))
		}
		r.mu.Unlock()
	}
	return h.Handler.Handle(ctx, rec)
}

func (h requestHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return requestHandler{h.Handler.WithAttrs(attrs)}
}

func (h requestHandler) WithGroup(name string) slog.Handler {
	return requestHandler{h.Handler.WithGroup(name)}
}
