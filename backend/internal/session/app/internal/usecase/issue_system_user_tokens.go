package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
)

// IssueSystemUserTokensUsecase issues tokens for the system user of an access key.
type IssueSystemUserTokensUsecase struct{ deps IssueSystemUserTokensDeps }

type IssueSystemUserTokensDeps struct {
	SystemUserDirectoryPort     port.SystemUserDirectoryPort
	LegacyAccessTokenCodecPort  port.LegacyAccessTokenCodecPort
	LegacyRefreshTokenCodecPort port.LegacyRefreshTokenCodecPort
}

type IssueSystemUserTokensInput struct {
	AccessKey string
}

type IssueSystemUserTokensOutput struct {
	Tokens *SystemTokens
}

func NewIssueSystemUserTokensUsecase(deps IssueSystemUserTokensDeps) *IssueSystemUserTokensUsecase {
	return &IssueSystemUserTokensUsecase{deps: deps}
}

func (u *IssueSystemUserTokensUsecase) Run(ctx context.Context, input IssueSystemUserTokensInput) (_ IssueSystemUserTokensOutput, err error) {
	defer derrors.Wrap(&err, "session.IssueSystemUserTokensUsecase.Run")
	subject, err := u.deps.SystemUserDirectoryPort.ByAccessKey(ctx, input.AccessKey)
	if err != nil {
		return IssueSystemUserTokensOutput{}, err
	}
	tokens, err := systemTokens(ctx, u.deps.LegacyAccessTokenCodecPort, u.deps.LegacyRefreshTokenCodecPort, *subject)
	if err != nil {
		return IssueSystemUserTokensOutput{}, err
	}
	return IssueSystemUserTokensOutput{Tokens: tokens}, nil
}
