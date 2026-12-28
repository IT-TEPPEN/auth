package app

import (
	"context"
	"strconv"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// StopAuthorizedAppUsecase: a person takes back what they allowed an app, and stops the refresh tokens
// it has of them (DELETE /api/v3/authorized-apps/{id}, ADR-027 §5). An app an administrator approved
// may sign them in again without asking.
type StopAuthorizedAppUsecase struct{ deps StopAuthorizedAppDeps }

type StopAuthorizedAppDeps struct {
	ConsentPort            ConsentPort
	RefreshTokenRepository domain.RefreshTokenRepository
	AuditLogPort           AuditLogPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type StopAuthorizedAppInput struct {
	Actor    principal.Principal
	ClientID string // from the path
}

func NewStopAuthorizedAppUsecase(deps StopAuthorizedAppDeps) *StopAuthorizedAppUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &StopAuthorizedAppUsecase{deps: deps}
}

// Run is ErrAppNotAuthorized if there is nothing to take back or stop. The consent goes first: a
// refresh token issued meanwhile is then either stopped here or refused for want of the consent.
func (u *StopAuthorizedAppUsecase) Run(ctx context.Context, in StopAuthorizedAppInput) (err error) {
	defer derrors.Wrap(&err, "session.StopAuthorizedAppUsecase.Run")
	if !in.Actor.IsUser() {
		return ErrNotSignedIn
	}
	account, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return err
	}
	client, err := domain.NewClientID(in.ClientID)
	if err != nil {
		return ErrAppNotAuthorized
	}
	consents, err := u.deps.ConsentPort.GivenBy(ctx, account)
	if err != nil {
		return err
	}
	_, consented := consents[client]
	if consented {
		if err := u.deps.ConsentPort.Revoke(ctx, client, account); err != nil {
			return err
		}
	}
	stopped, err := u.deps.RefreshTokenRepository.StopAllForApp(ctx, client, account, u.deps.Now())
	switch {
	case err != nil:
		return err
	case stopped > 0:
		return u.deps.AuditLogPort.Record(ctx, userTokensStopped(account, client, stopped))
	case !consented:
		return ErrAppNotAuthorized
	}
	return nil
}

func userTokensStopped(account domain.AccountID, client domain.ClientID, count int64) audit.Event {
	return audit.Event{
		Actor: audit.UserActor(account.Int64()), Action: actionStopUserTokens,
		Target: &audit.Target{Type: "users", ID: strconv.FormatInt(account.Int64(), 10)}, Result: audit.Success,
		Details: map[string]any{"client_id": client.String(), "stopped": count},
	}
}
