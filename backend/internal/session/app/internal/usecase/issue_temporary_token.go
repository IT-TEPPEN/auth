package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// IssueTemporaryTokenUsecase issues a temporary token for the system user of an access key. It is
// stored, but no endpoint accepts it yet.
type IssueTemporaryTokenUsecase struct{ deps IssueTemporaryTokenDeps }

type IssueTemporaryTokenDeps struct {
	SystemUserDirectoryPort  port.SystemUserDirectoryPort
	TemporaryTokenRepository domain.TemporaryTokenRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type IssueTemporaryTokenInput struct {
	AccessKey string
}

type IssueTemporaryTokenOutput struct {
	Token     string
	ExpiresAt time.Time
}

func NewIssueTemporaryTokenUsecase(deps IssueTemporaryTokenDeps) *IssueTemporaryTokenUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &IssueTemporaryTokenUsecase{deps: deps}
}

func (u *IssueTemporaryTokenUsecase) Run(ctx context.Context, input IssueTemporaryTokenInput) (_ IssueTemporaryTokenOutput, err error) {
	defer derrors.Wrap(&err, "session.IssueTemporaryTokenUsecase.Run")
	subject, err := u.deps.SystemUserDirectoryPort.ByAccessKey(ctx, input.AccessKey)
	if err != nil {
		return IssueTemporaryTokenOutput{}, err
	}
	if err := domain.SystemUserAvailable(*subject); err != nil {
		return IssueTemporaryTokenOutput{}, err
	}
	random, err := secret.RandomString(domain.TemporaryTokenSecretRandomLength)
	if err != nil {
		return IssueTemporaryTokenOutput{}, err
	}
	tokenSecret, err := domain.NewTemporaryTokenSecret(random)
	if err != nil {
		return IssueTemporaryTokenOutput{}, err
	}
	token, err := domain.NewTemporaryToken(tokenSecret, subject.ID, u.deps.Now())
	if err != nil {
		return IssueTemporaryTokenOutput{}, err
	}
	if err := u.deps.TemporaryTokenRepository.Save(ctx, token); err != nil {
		return IssueTemporaryTokenOutput{}, err
	}
	return IssueTemporaryTokenOutput{Token: tokenSecret.Reveal(), ExpiresAt: token.ExpiresAt()}, nil
}
