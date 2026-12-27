package usecase

import (
	"errors"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/audit/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// The filter knows every actor type and result that platform/audit records.
func TestFilterReadsWhatIsRecorded(t *testing.T) {
	for _, actorType := range []audit.ActorType{audit.User, audit.SystemUser, audit.Anonymous, audit.System} {
		for _, result := range []audit.Result{audit.Success, audit.Failure, audit.Denied} {
			f, err := filterOf(FilterInput{ActorType: string(actorType), Result: string(result)})
			if err != nil || f.ActorType.String() != string(actorType) || f.Result.String() != string(result) {
				t.Errorf("%s %s: %+v, %v", actorType, result, f, err)
			}
		}
	}
	if f, err := filterOf(FilterInput{}); err != nil || f.ActorType != nil || f.Result != nil {
		t.Errorf("empty: %+v, %v", f, err)
	}
}

func TestFilterRefusesUnknownValues(t *testing.T) {
	if _, err := filterOf(FilterInput{ActorType: "robot"}); !errors.Is(err, domain.ErrUnknownActorType) {
		t.Errorf("actor type: %v", err)
	}
	if _, err := filterOf(FilterInput{Result: "ok"}); !errors.Is(err, domain.ErrUnknownResult) {
		t.Errorf("result: %v", err)
	}
}
