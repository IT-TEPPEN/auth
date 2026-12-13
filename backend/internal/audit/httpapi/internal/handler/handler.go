// Package handler serves /api/audit-events and /api/v3/audit-events, the admin screen's audit log (ADR-012 §4, ADR-018). It may import
// errmap and other layers' entry points only.
package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/audit/app"
	"github.com/IT-TEPPEN/auth/internal/audit/domain"
	"github.com/IT-TEPPEN/auth/internal/audit/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

type Usecases struct {
	ListAuditEventsUsecase   *app.ListAuditEventsUsecase
	ExportAuditEventsUsecase *app.ExportAuditEventsUsecase
}

type Handler struct {
	usecases      Usecases
	requireSignIn gin.HandlerFunc
}

// requireSignIn is the session context's middleware.
func NewHandler(usecases Usecases, requireSignIn gin.HandlerFunc) *Handler {
	return &Handler{usecases: usecases, requireSignIn: requireSignIn}
}

// deprecatedSince is when /api/audit-events was deprecated in favour of /api/v3 (ADR-018 §7). It
// is removed in 2.0.0.
var deprecatedSince = time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)

func (h *Handler) Register(api *gin.RouterGroup) {
	g := api.Group("/audit-events")
	g.GET("", httpx.Deprecated(deprecatedSince, httpx.V3Prefix+"/audit-events"), h.requireSignIn, h.list)
	g.GET("/export", httpx.Deprecated(deprecatedSince, httpx.V3Prefix+"/audit-events/export"), h.requireSignIn, h.export)
}

func (h *Handler) list(c *gin.Context) {
	f, ok := filter(c)
	if !ok {
		return
	}
	page, err := h.usecases.ListAuditEventsUsecase.Run(c, app.ListAuditEventsInput{Actor: httpx.PrincipalOf(c), Filter: f})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	events := make([]gin.H, len(page.Events))
	for i, e := range page.Events {
		events[i] = eventResponse(e)
	}
	var next any
	if page.NextBeforeID > 0 {
		next = page.NextBeforeID
	}
	c.JSON(http.StatusOK, gin.H{"events": events, "next_before_id": next})
}

func (h *Handler) export(c *gin.Context) {
	f, ok := filter(c)
	if !ok {
		return
	}
	output, err := h.usecases.ExportAuditEventsUsecase.Run(c, app.ExportAuditEventsInput{Actor: httpx.PrincipalOf(c), Filter: f})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	writeCSV(c, output.Events, time.Now())
}

// filter reads the query. Times are RFC 3339 with an offset (the screen sends the start of a day
// in the browser's time zone). On failure it responds 422 like the other APIs.
func filter(c *gin.Context) (domain.Filter, bool) {
	var f domain.Filter
	var ok bool
	if f.From, ok = queryTime(c, "from"); !ok {
		return f, false
	}
	if f.To, ok = queryTime(c, "to"); !ok {
		return f, false
	}
	actorTypes := []string{"", string(audit.User), string(audit.SystemUser), string(audit.Anonymous), string(audit.System)}
	if f.ActorType, ok = httpx.QueryChoice(c, "actor_type", "", actorTypes...); !ok {
		return f, false
	}
	results := []string{"", string(audit.Success), string(audit.Failure), string(audit.Denied)}
	if f.Result, ok = httpx.QueryChoice(c, "result", "", results...); !ok {
		return f, false
	}
	before, ok := httpx.QueryInt(c, "before_id")
	if !ok {
		return f, false
	}
	if before != nil {
		f.BeforeID = *before
	}
	f.ActorID = c.Query("actor_id")
	f.Action = c.Query("action")
	f.TargetType = c.Query("target_type")
	f.TargetID = c.Query("target_id")
	return f, true
}

func queryTime(c *gin.Context, name string) (*time.Time, bool) {
	raw := c.Query(name)
	if raw == "" {
		return nil, true
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		httpx.Unprocessable(c, []gin.H{{"type": "datetime_parsing", "loc": []any{"query", name},
			"msg": "Input should be a valid datetime (RFC 3339)", "input": raw}})
		return nil, false
	}
	return &t, true
}

// eventResponse has an empty value as null. actor_* and target_* name the user when they are one.
func eventResponse(e app.Event) gin.H {
	out := gin.H{
		"id":          e.ID,
		"occurred_at": httpx.Timestamp(e.OccurredAt),
		"actor_type":  e.ActorType,
		"actor_id":    orNull(e.ActorID),
		"action":      e.Action,
		"target_type": orNull(e.TargetType),
		"target_id":   orNull(e.TargetID),
		"result":      e.Result,
		"reason":      orNull(e.Reason),
		"ip":          orNull(e.IP),
		"user_agent":  orNull(e.UserAgent),
		"request_id":  orNull(e.RequestID),
		"trace_id":    orNull(e.TraceID),
		"details":     e.Details,
	}
	out["actor_email"], out["actor_name"] = userFields(e.ActorUser)
	out["target_email"], out["target_name"] = userFields(e.TargetUser)
	return out
}

func userFields(u *app.User) (email, name any) {
	if u == nil {
		return nil, nil
	}
	return u.Email, orNull(u.Name)
}

func orNull(s string) any {
	if s == "" {
		return nil
	}
	return s
}
