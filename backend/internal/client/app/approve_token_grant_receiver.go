package app

import (
	"context"
	"strconv"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// ApproveTokenGrantReceiverUsecase: an administrator approves an API as a receiver of token grants, for
// with the types of authorization_details it takes, or replaces them (PUT /api/v3/apis/{id}/token-grant-receiver, ADR-010
// §1.3). Input errors are answered before the permission, as in ChangeAPIUsecase.
type ApproveTokenGrantReceiverUsecase struct {
	deps ApproveTokenGrantReceiverDeps
}

type ApproveTokenGrantReceiverDeps struct {
	APIRepository domain.APIRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ApproveTokenGrantReceiverInput struct {
	Actor                     principal.Principal
	APIID                     string // from the path
	AuthorizationDetailsTypes []string
}

type ApproveTokenGrantReceiverOutput struct {
	API *domain.API // after the change
}

func NewApproveTokenGrantReceiverUsecase(deps ApproveTokenGrantReceiverDeps) *ApproveTokenGrantReceiverUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ApproveTokenGrantReceiverUsecase{deps: deps}
}

func (u *ApproveTokenGrantReceiverUsecase) Run(ctx context.Context, in ApproveTokenGrantReceiverInput) (_ ApproveTokenGrantReceiverOutput, err error) {
	defer derrors.Wrap(&err, "client.ApproveTokenGrantReceiverUsecase.Run")
	types, err := validateAuthorizationDetailsTypes(in.AuthorizationDetailsTypes)
	if err != nil {
		return ApproveTokenGrantReceiverOutput{}, err
	}
	id, err := domain.NewAPIID(in.APIID)
	if err != nil {
		return ApproveTokenGrantReceiverOutput{}, domain.ErrAPINotFound
	}
	if !in.Actor.IsAdmin() {
		return ApproveTokenGrantReceiverOutput{}, audit.Deny(ErrNotAllowedApproveTokenGrantReceiver, actionApproveTokenGrantReceiver, apiTarget(id))
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return ApproveTokenGrantReceiverOutput{}, err
	}
	var approved *domain.API
	err = u.deps.APIRepository.Update(ctx, id, func(_ context.Context, api *domain.API) error {
		approved = api
		return api.ApproveTokenGrantReceiver(types, by, u.deps.Now())
	})
	if err != nil {
		return ApproveTokenGrantReceiverOutput{}, err
	}
	return ApproveTokenGrantReceiverOutput{API: approved}, nil
}

func validateAuthorizationDetailsTypes(in []string) ([]domain.AuthorizationDetailsType, error) {
	const field = "authorization_details_types"
	var v validation.Violations
	switch {
	case len(in) == 0:
		v.Add(field, &validation.Violation{Kind: validation.KindTooShort, Min: 1})
	case len(in) > domain.MaxAuthorizationDetailsTypes:
		v.Add(field, &validation.Violation{Kind: validation.KindTooLong, Max: domain.MaxAuthorizationDetailsTypes})
	}
	types := make([]domain.AuthorizationDetailsType, len(in))
	seen := map[string]bool{}
	for i, raw := range in {
		var err error
		if types[i], err = domain.NewAuthorizationDetailsType(raw); err == nil && seen[raw] {
			err = &validation.Violation{Kind: validation.KindDuplicate}
		}
		seen[raw] = true
		v.Add(field+"."+strconv.Itoa(i), err)
	}
	return types, v.Err()
}
