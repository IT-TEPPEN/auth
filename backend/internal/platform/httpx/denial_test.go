package httpx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/logging"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
)

type recorded struct {
	events []audit.Event
	ctxOK  bool
	err    error
}

func (r *recorded) Record(ctx context.Context, e audit.Event) error {
	_, r.ctxOK = logging.RequestOf(ctx)
	r.events = append(r.events, e)
	return r.err
}

var (
	errNotAllowed = errors.New("not allowed")
	errProfile    = errors.New("no profile")
	errMissing    = errors.New("missing")
)

var testCodes = []ErrorCode{
	{Err: errNotAllowed, Status: http.StatusForbidden, Code: "T1", Message: "許可されていません。"},
	{Err: errProfile, Status: http.StatusForbidden, Code: "T2", Message: "登録されていません。"},
	{Err: errMissing, Status: http.StatusNotFound, Code: "T3", Message: "見つかりません。"},
}

func denialRouter(t *testing.T, log AuditLog, err error, who principal.Principal) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router, groups := New(config.Config{Port: "0"}, log)
	api := groups.API
	api.DELETE("/things/:id", func(c *gin.Context) {
		if !who.IsAnonymous() {
			SetPrincipal(c, who)
		}
		WriteError(c, fmt.Errorf("thing.Service.Delete: %w", err), testCodes)
	})
	return router
}

func callDelete(router http.Handler) int {
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/things/3", nil))
	return rec.Code
}

func TestRefusalIsRecorded(t *testing.T) {
	log := &recorded{}
	denial := audit.DenyWith(errNotAllowed, "things:delete", &audit.Target{Type: "things", ID: "3"}, map[string]any{"k": "v"})
	if code := callDelete(denialRouter(t, log, denial, principaltest.User(7, false))); code != http.StatusForbidden {
		t.Fatalf("status = %d", code)
	}
	if len(log.events) != 1 {
		t.Fatalf("events = %v", log.events)
	}
	e := log.events[0]
	if e.Actor != audit.UserActor(7) || e.Action != "things:delete" || *e.Target != (audit.Target{Type: "things", ID: "3"}) ||
		e.Result != audit.Denied || e.Reason != "not_allowed" || e.Details["k"] != "v" {
		t.Errorf("event = %+v", e)
	}
	if err := e.Validate(); err != nil {
		t.Error(err)
	}
	if !log.ctxOK {
		t.Error("記録に、リクエストの情報（IP など）が渡っていません")
	}
}

func TestRefusalWithoutSignInIsAnonymous(t *testing.T) {
	log := &recorded{}
	callDelete(denialRouter(t, log, audit.Deny(errNotAllowed, "things:delete", nil), principal.Anonymous))
	if len(log.events) != 1 || log.events[0].Actor != audit.AnonymousActor {
		t.Errorf("events = %+v", log.events)
	}
}

func TestRefusalOfSystemUserNamesIt(t *testing.T) {
	log := &recorded{}
	sys, err := principal.SystemUser("sysuser-abc")
	if err != nil {
		t.Fatal(err)
	}
	callDelete(denialRouter(t, log, audit.Deny(errNotAllowed, "things:delete", nil), sys))
	want := audit.Actor{Type: audit.SystemUser, ID: "sysuser-abc"}
	if len(log.events) != 1 || log.events[0].Actor != want {
		t.Errorf("events = %+v", log.events)
	}
}

func TestOnlyLabelledRefusalsAreRecorded(t *testing.T) {
	for name, err := range map[string]error{
		"403 だが権限ではない":     errProfile,
		"Deny だが 403 ではない": audit.Deny(errMissing, "things:delete", nil),
	} {
		log := &recorded{}
		callDelete(denialRouter(t, log, err, principaltest.User(7, false)))
		if len(log.events) != 0 {
			t.Errorf("%s: events = %+v", name, log.events)
		}
	}
}

// The request has already failed: a write error is only logged.
func TestRefusalStaysForbiddenWhenRecordingFails(t *testing.T) {
	log := &recorded{err: errors.New("db down")}
	if code := callDelete(denialRouter(t, log, audit.Deny(errNotAllowed, "things:delete", nil), principaltest.User(7, false))); code != http.StatusForbidden {
		t.Errorf("status = %d", code)
	}
}
