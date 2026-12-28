package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// RequestApprovalUsecase: an owner requests the approval of their app
// (POST /api/v3/apps/{id}/approval-requests, ADR-026 §8). The key is taken from the app's URL; the
// owner of an app without one pastes it.
type RequestApprovalUsecase struct{ deps RequestApprovalDeps }

type RequestApprovalDeps struct {
	AppRepository domain.AppRepository
	AppKeyPort    port.AppKeyPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RequestApprovalInput struct {
	Actor         principal.Principal
	AppID         string // from the path
	RepositoryURL string
	PublicKey     string // a JWK; empty for an app with a URL
}

type RequestApprovalOutput struct {
	App *domain.App // after the change
}

func NewRequestApprovalUsecase(deps RequestApprovalDeps) *RequestApprovalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RequestApprovalUsecase{deps: deps}
}

func (u *RequestApprovalUsecase) Run(ctx context.Context, in RequestApprovalInput) (_ RequestApprovalOutput, err error) {
	defer derrors.Wrap(&err, "client.RequestApprovalUsecase.Run")
	repository, err := domain.ValidateApprovalRequest(in.RepositoryURL)
	if err != nil {
		return RequestApprovalOutput{}, err
	}
	appID, err := domain.NewAppID(in.AppID)
	if err != nil {
		return RequestApprovalOutput{}, domain.ErrAppNotFound
	}
	found, err := u.deps.AppRepository.Find(ctx, appID)
	if err != nil {
		return RequestApprovalOutput{}, err
	}
	if found == nil {
		return RequestApprovalOutput{}, domain.ErrAppNotFound
	}
	if !isOwner(in.Actor, found) {
		return RequestApprovalOutput{}, audit.Deny(ErrNotAllowedRequestApproval, actionRequestApproval, appTarget(appID))
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return RequestApprovalOutput{}, err
	}
	key, err := u.keyOf(ctx, found.URL(), in.PublicKey)
	if err != nil {
		return RequestApprovalOutput{}, err
	}
	id, err := u.deps.AppRepository.NextApprovalRequestID(ctx)
	if err != nil {
		return RequestApprovalOutput{}, err
	}
	request := domain.ApprovalRequestValues{ID: id, Key: key, URL: found.URL(), Repository: repository}
	var requested *domain.App
	err = u.deps.AppRepository.Update(ctx, appID, func(_ context.Context, app *domain.App) error {
		requested = app
		return app.RequestApproval(request, by, u.deps.Now())
	})
	if err != nil {
		return RequestApprovalOutput{}, err
	}
	return RequestApprovalOutput{App: requested}, nil
}

func (u *RequestApprovalUsecase) keyOf(ctx context.Context, url domain.AppURL, pasted string) (domain.PublicKey, error) {
	if !url.IsZero() {
		if pasted != "" {
			return domain.PublicKey{}, ErrPastedKeyOfAppWithURL
		}
		return u.deps.AppKeyPort.FetchFrom(ctx, url)
	}
	var v validation.Violations
	if pasted == "" {
		v.Add("public_key", &validation.Violation{Kind: validation.KindTooShort, Min: 1})
		return domain.PublicKey{}, v.Err()
	}
	key, err := u.deps.AppKeyPort.Read(ctx, pasted)
	if errors.Is(err, domain.ErrInvalidPublicKey) {
		v.Add("public_key", &validation.Violation{Kind: validation.KindInvalidFormat})
		return domain.PublicKey{}, v.Err()
	}
	return key, err
}
