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

// ParseFormat reads LOG_FORMAT. Empty means JSON, which CloudWatch Logs Insights reads field by field
// (ADR-012); text stays available for reading logs on a terminal.
func ParseFormat(s string) (Format, error) {
	switch Format(s) {
	case Text:
		return Text, nil
	case "", JSON:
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

// Request describes the HTTP request being served. Only ID and TraceID are added to every line; the
// audit log also records where the request came from.
type Request struct {
	// ID is made by this server for every request.
	ID string
	// TraceID links the calls across applications and may come from the caller.
	TraceID   string
	IP        string
	UserAgent string
}

// request is shared by pointer so that the actor set by the sign-in check, deep in the handler
// chain, also reaches the request log written after the handlers return.
type request struct {
	Request

	mu        sync.Mutex
	actorType string
	actorID   string
}

func StartRequest(ctx context.Context, r Request) context.Context {
	return context.WithValue(ctx, requestKey{}, &request{Request: r})
}

// RequestOf reports false outside a request.
func RequestOf(ctx context.Context) (Request, bool) {
	if r := requestOf(ctx); r != nil {
		return r.Request, true
	}
	return Request{}, false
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
		rec.AddAttrs(slog.String("request_id", r.ID), slog.String("trace_id", r.TraceID))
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
