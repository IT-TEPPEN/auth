package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
)

// racingAPIs has no API until Create, which finds that another server has just registered it.
type racingAPIs struct {
	domain.APIRepository
	created bool
	updates int
}

func (r *racingAPIs) Update(_ context.Context, _ domain.APIID, change func(*domain.API) error) error {
	r.updates++
	if !r.created {
		return domain.ErrAPINotFound
	}
	identifier, err := domain.NewIdentifier("https://auth.example/api", domain.HTTPSOnly)
	if err != nil {
		return err
	}
	api, err := domain.NewSelfAPI(identifier, time.Now())
	if err != nil {
		return err
	}
	return change(api)
}

func (r *racingAPIs) Create(context.Context, *domain.API) error {
	r.created = true
	return domain.ErrDuplicateAPIID
}

func TestKeepSelfAPIUpdatesWhatAnotherServerRegistered(t *testing.T) {
	apis := &racingAPIs{}
	err := NewKeepSelfAPIUsecase(KeepSelfAPIDeps{APIRepository: apis}).Run(context.Background(),
		KeepSelfAPIInput{IssuerURL: "https://auth.example", Schemes: domain.HTTPSOnly})
	if err != nil || apis.updates != 2 {
		t.Errorf("err = %v, updates = %d", err, apis.updates)
	}
}
