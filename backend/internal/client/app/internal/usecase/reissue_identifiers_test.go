package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
)

var errStored = errors.New("stored")

// failingAPIs lists two app APIs and fails to update the first.
type failingAPIs struct {
	domain.APIRepository
	updated []domain.APIID
}

func (f *failingAPIs) List(context.Context) ([]*domain.API, error) {
	values, err := domain.ValidateAPI(domain.APIInput{Name: "API"})
	if err != nil {
		return nil, err
	}
	by, err := domain.NewAccountID(7)
	if err != nil {
		return nil, err
	}
	var apis []*domain.API
	for _, name := range []string{"first001", "second01"} {
		id, err := domain.NewAPIID("api-" + name)
		if err != nil {
			return nil, err
		}
		app, err := domain.NewAppID("app-" + name)
		if err != nil {
			return nil, err
		}
		identifier, err := domain.APIIdentifier("https://old.example", id, domain.HTTPSOnly)
		if err != nil {
			return nil, err
		}
		api, err := domain.NewAPI(id, app, identifier, values, by, time.Now())
		if err != nil {
			return nil, err
		}
		apis = append(apis, api)
	}
	return apis, nil
}

func (f *failingAPIs) Update(_ context.Context, id domain.APIID, _ func(*domain.API) error) error {
	f.updated = append(f.updated, id)
	if len(f.updated) == 1 {
		return errStored
	}
	return nil
}

func TestReissueIdentifiersTriesEveryAPI(t *testing.T) {
	apis := &failingAPIs{}
	err := NewReissueIdentifiersUsecase(ReissueIdentifiersDeps{APIRepository: apis}).Run(context.Background(),
		ReissueIdentifiersInput{IssuerURL: "https://new.example", Schemes: domain.HTTPSOnly})
	if !errors.Is(err, errStored) || len(apis.updated) != 2 {
		t.Errorf("err = %v, updated = %v", err, apis.updated)
	}
}
