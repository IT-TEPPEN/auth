package handler

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/audit/app"
	"github.com/IT-TEPPEN/auth/internal/audit/domain"
	"github.com/IT-TEPPEN/auth/internal/audit/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

// RegisterV3 serves the audit log in the shape of ADR-018. The use cases are the same as /api/audit-events.
func (h *Handler) RegisterV3(v3 *gin.RouterGroup) {
	g := v3.Group("/audit-events", h.requireSignIn)
	g.GET("", h.listV3)
	g.GET("/export", h.exportV3)
}

// cursorPrefix versions the content of the cursor, so that a later format can tell old cursors apart.
const cursorPrefix = "b1:"

func (h *Handler) listV3(c *gin.Context) {
	f, ok := filterV3(c, true)
	if !ok {
		return
	}
	page, err := h.usecases.ListAuditEventsUsecase.Run(c, app.ListAuditEventsInput{Actor: httpx.PrincipalOf(c), Filter: f})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, len(page.Events))
	for i, e := range page.Events {
		items[i] = eventResponse(e)
	}
	var next any
	if page.NextBeforeID > 0 {
		next = httpx.EncodeCursor(cursorPrefix + strconv.FormatInt(page.NextBeforeID, 10))
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "next_cursor": next})
}

func (h *Handler) exportV3(c *gin.Context) {
	f, ok := filterV3(c, false)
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

// filterV3 reads the same conditions as filter and answers every wrong one at once.
func filterV3(c *gin.Context, paged bool) (domain.Filter, bool) {
	var f domain.Filter
	var errs []httpx.InputError
	wrong := func(field, code, msg string) {
		errs = append(errs, httpx.InputError{In: "query", Field: field, Code: code, Message: msg})
	}
	at := func(name string) *time.Time {
		raw := c.Query(name)
		if raw == "" {
			return nil
		}
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			wrong(name, httpx.InputInvalidFormat, "日時は RFC 3339（例：2026-12-01T00:00:00+09:00）で指定してください。")
			return nil
		}
		return &t
	}
	f.From, f.To = at("from"), at("to")
	choice := func(name string, choices ...string) string {
		raw := c.Query(name)
		if raw != "" && !slices.Contains(choices, raw) {
			wrong(name, httpx.InputNotOneOf, strings.Join(choices, "・")+" のどれかを指定してください。")
			return ""
		}
		return raw
	}
	f.ActorType = choice("actor_type", string(audit.User), string(audit.SystemUser), string(audit.Anonymous), string(audit.System))
	f.Result = choice("result", string(audit.Success), string(audit.Failure), string(audit.Denied))
	if raw := c.Query("cursor"); paged && raw != "" {
		if id, ok := beforeID(raw); ok {
			f.BeforeID = id
		} else {
			wrong("cursor", httpx.InputInvalidFormat, "前のページの next_cursor をそのまま指定してください。")
		}
	}
	f.ActorID = c.Query("actor_id")
	f.Action = c.Query("action")
	f.TargetType = c.Query("target_type")
	f.TargetID = c.Query("target_id")
	if len(errs) > 0 {
		httpx.WriteInputErrors(c, errs)
		return f, false
	}
	return f, true
}

func beforeID(cursor string) (int64, bool) {
	s, ok := httpx.DecodeCursor(cursor)
	if !ok {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.TrimPrefix(s, cursorPrefix), 10, 64)
	return n, err == nil && strings.HasPrefix(s, cursorPrefix) && n > 0
}
