package handler

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/audit/app"
)

// csvZone is the time zone of the CSV file, read by people in Japan (UTC+9, no daylight saving).
var csvZone = time.FixedZone("JST", 9*60*60)

var csvHeader = []string{
	"id", "occurred_at", "actor_type", "actor_id", "actor_email", "actor_name", "action",
	"target_type", "target_id", "target_email", "target_name", "result", "reason",
	"ip", "user_agent", "request_id", "trace_id", "details",
}

// writeCSV answers a UTF-8 CSV file with a BOM, so that Excel reads the Japanese text.
func writeCSV(c *gin.Context, events []app.Event, now time.Time) {
	name := "audit-events-" + now.In(csvZone).Format("20060102-150405") + ".csv"
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	c.Status(http.StatusOK)
	_, _ = c.Writer.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(c.Writer)
	_ = w.Write(csvHeader)
	for _, e := range events {
		details, _ := json.Marshal(e.Details)
		actorEmail, actorName := userStrings(e.ActorUser)
		targetEmail, targetName := userStrings(e.TargetUser)
		row := []string{
			strconv.FormatInt(e.ID, 10), e.OccurredAt.In(csvZone).Format(time.RFC3339), e.ActorType, e.ActorID,
			actorEmail, actorName, e.Action, e.TargetType, e.TargetID, targetEmail, targetName, e.Result, e.Reason,
			e.IP, e.UserAgent, e.RequestID, e.TraceID, string(details),
		}
		for i := range row {
			row[i] = safeCell(row[i])
		}
		_ = w.Write(row)
	}
	w.Flush()
}

func userStrings(u *app.User) (email, name string) {
	if u == nil {
		return "", ""
	}
	return u.Email, u.Name
}

// safeCell keeps a spreadsheet from reading a cell as a formula (CSV injection): values such as the
// user agent and the email entered at a failed sign-in come from anyone.
func safeCell(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}
