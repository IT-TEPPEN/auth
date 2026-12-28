package app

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

func (r *racingAPIs) Update(ctx context.Context, _ domain.APIID, change func(context.Context, *domain.API) error) error {
	r.updates++
	if !r.created {
		return domain.ErrAPINotFound
	}
	api, err := domain.NewSelfAPI(domain.SelfAPIID, time.Now())
	if err != nil {
		return err
	}
	return change(ctx, api)
}

func (r *racingAPIs) Create(context.Context, *domain.API) error {
	r.created = true
	return domain.ErrDuplicateAPIID
}

func TestKeepSelfAPIUpdatesWhatAnotherServerRegistered(t *testing.T) {
	apis := &racingAPIs{}
	err := NewKeepSelfAPIInternalUsecase(KeepSelfAPIInternalDeps{APIRepository: apis}).Run(context.Background(), KeepSelfAPIInternalInput{APIID: domain.SelfAPIID.String()})
	if err != nil || apis.updates != 2 {
		t.Errorf("err = %v, updates = %d", err, apis.updates)
	}
}
