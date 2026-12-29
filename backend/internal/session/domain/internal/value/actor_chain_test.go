package value

import (
	"errors"
	"testing"
	"time"
)

func TestARequestGoesThroughAFewAppsOnly(t *testing.T) {
	account, _ := NewAccountID(1)
	subject, _ := UserSubject(account)
	audience, _ := NewResourceAudience("https://auth.example.com/apis/api-1")
	id, _ := NewTokenID("jti")
	lifetime, _ := NewAccessTokenLifetime(time.Minute)
	of := func(client ClientID, actors ActorChain) (StandardAccessToken, error) {
		return NewStandardAccessToken(StandardAccessTokenClaims{
			Subject: subject, Client: client, Actors: actors, Audience: audience, ID: id, IssuedAt: time.Now(), Lifetime: lifetime,
		})
	}
	a, _ := NewClientID("app-a")
	b, _ := NewClientID("app-b")
	token, err := of(a, ActorChain{})
	if err != nil {
		t.Fatal(err)
	}
	// Two apps that call each other in a circle.
	next, other := b, a
	for apps := 2; apps <= MaxActors; apps++ {
		actors, err := token.ActorsAt(next)
		if err != nil || len(actors.Clients()) != apps {
			t.Fatalf("%d apps = %v, %v", apps, actors, err)
		}
		if _, err := of(other, actors); !errors.Is(err, ErrInvalidActorChain) {
			t.Errorf("a token of an app that does not call = %v", err)
		}
		if token, err = of(next, actors); err != nil {
			t.Fatal(err)
		}
		next, other = other, next
	}
	if _, err := token.ActorsAt(next); !errors.Is(err, ErrTooManyActors) {
		t.Errorf("one app too many = %v", err)
	}
}

func TestLifetimeUntil(t *testing.T) {
	issuedAt := time.Unix(1_800_000_000, 900_000_000) // iat is the second it falls in
	hour, _ := NewAccessTokenLifetime(time.Hour)
	for end, want := range map[time.Duration]time.Duration{2 * time.Hour: time.Hour, time.Minute: time.Minute, 0: 0, -time.Second: 0} {
		got, err := hour.Until(time.Unix(1_800_000_000, 0).Add(end), issuedAt)
		if got.Duration() != want || (err != nil) != (want == 0) {
			t.Errorf("ending %v later = %v, %v", end, got.Duration(), err)
		}
	}
}
