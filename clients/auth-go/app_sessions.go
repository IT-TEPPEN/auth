package teppenauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"
)

const (
	// As long as a sign-in of the auth app lasts at most (its ADR-027 §2).
	sessionLasts = 30 * 24 * time.Hour
	checkAfter   = 5 * time.Minute
	// Longer than the requests of one check may take.
	claimFor     = 25 * time.Second
	waitForCheck = 10 * time.Second
)

// Profile is of who is signed in, as the auth app said within the last minutes.
type Profile struct {
	ID int64 `json:"id"`
	// nil for a person who has not registered a profile on the auth app.
	Email       *string `json:"email"`
	Name        *string `json:"name"`
	LastName    *string `json:"last_name"`
	FirstName   *string `json:"first_name"`
	EmployeeNum *string `json:"employee_num"`
	PHSNumber   *string `json:"phs_number"`
	// nil until an owner of the app requests own-organization:read.
	Organizations []UserOrganization `json:"organizations"`
}

type UserOrganization struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	FullName string `json:"full_name"`
}

// session: all times are of the clock, in seconds, as every process of the app reads them.
type session struct {
	User         Profile `json:"user"`
	AccessToken  string  `json:"access_token"`
	RefreshToken string  `json:"refresh_token"`
	IDToken      string  `json:"id_token"`
	CheckedAt    float64 `json:"checked_at"`
	ExpiresAt    float64 `json:"expires_at"`
	// One request checks at a time: a refresh token used twice stops every sign-in of the person.
	ClaimedUntil float64 `json:"claimed_until"`
	// What the sign-in asked for (authApp.asksFor).
	AskedFor string `json:"asked_for"`
}

// appSessions are who is signed in to this app, by the session ID in the browser's cookie.
type appSessions struct {
	store   SessionStore
	authApp *authApp
}

// start returns the ID of a new session.
func (s *appSessions) start(ctx context.Context, userID int64, t tokens, askedFor string) (string, error) {
	user, err := s.authApp.userInfo(ctx, t.access, userID)
	if err != nil {
		return "", err
	}
	expiresAt := time.Now().Add(sessionLasts)
	started := session{
		User: user, AccessToken: t.access, RefreshToken: t.refresh, IDToken: t.id,
		CheckedAt: clock(), ExpiresAt: float64(expiresAt.Unix()), AskedFor: askedFor,
	}
	id := random(32)
	return id, s.store.Add(ctx, storeKey(id), started.text(), expiresAt)
}

// findIDToken returns "" if there is no such session.
func (s *appSessions) findIDToken(ctx context.Context, id string) (string, error) {
	text, found, err := s.store.Read(ctx, storeKey(id))
	if err != nil || !found {
		return "", err
	}
	stored, _ := parseSession(text)
	return stored.IDToken, nil
}

func (s *appSessions) end(ctx context.Context, id string) error {
	return s.store.Delete(ctx, storeKey(id))
}

// errNotSignedIn: nobody is signed in any more, or has yet to be asked for something the app now needs.
var errNotSignedIn = errors.New("not signed in")

// find returns errNotSignedIn, or an authAppError if the auth app cannot be asked when it has to be. The
// access token is another one than refusedToken.
func (s *appSessions) find(ctx context.Context, id, refusedToken string) (session, error) {
	key := storeKey(id)
	giveUpAt := time.Now().Add(waitForCheck)
	for {
		text, found, err := s.store.Read(ctx, key)
		if err != nil {
			return session{}, err
		}
		if !found {
			return session{}, errNotSignedIn
		}
		stored, ok := parseSession(text)
		now := clock()
		if !ok || now >= stored.ExpiresAt || !includesAll(stored.AskedFor, s.authApp.asksFor()) {
			return session{}, errNotSignedIn
		}
		if now < stored.CheckedAt+checkAfter.Seconds() && stored.AccessToken != refusedToken {
			return stored, nil
		}
		if now >= stored.ClaimedUntil {
			// From here on it does not stop when the browser goes away: the auth app may have replaced the
			// refresh token already.
			ctx := context.WithoutCancel(ctx)
			claimed := stored.claimed().text()
			replaced, err := s.store.Replace(ctx, key, text, claimed)
			if err != nil {
				return session{}, err
			}
			if replaced {
				return s.check(ctx, key, claimed, stored)
			}
			continue
		}
		if time.Now().After(giveUpAt) {
			return session{}, &authAppError{cause: errors.New("another request is still asking")}
		}
		select {
		case <-ctx.Done():
			return session{}, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// check asks the auth app whether the person is still signed in, and who they are now. text is the
// claimed one; current is what it holds without the claim.
func (s *appSessions) check(ctx context.Context, key, text string, current session) (session, error) {
	// release gives the claim back, for the next request to ask again.
	release := func(err error) (session, error) {
		_, storeErr := s.store.Replace(ctx, key, text, current.text())
		return session{}, errors.Join(err, storeErr)
	}
	t, err := s.authApp.refresh(ctx, current.RefreshToken)
	if refusedWith(err, "invalid_grant") {
		if err := s.store.Delete(ctx, key); err != nil {
			return session{}, err
		}
		return session{}, errNotSignedIn
	}
	if err != nil {
		return release(err)
	}
	// Kept before anything else can fail: the one before may not be used again.
	current.AccessToken, current.RefreshToken, current.IDToken = t.access, t.refresh, t.id
	kept := current.claimed().text()
	if err := s.replace(ctx, key, text, kept); err != nil {
		return session{}, err
	}
	text = kept
	user, err := s.authApp.userInfo(ctx, t.access, current.User.ID)
	if err != nil {
		return release(err)
	}
	checked := current
	checked.User, checked.CheckedAt = user, clock()
	if err := s.replace(ctx, key, text, checked.text()); err != nil {
		return session{}, err
	}
	return checked, nil
}

// replace returns errNotSignedIn if the person signed out meanwhile.
func (s *appSessions) replace(ctx context.Context, key, text, newText string) error {
	replaced, err := s.store.Replace(ctx, key, text, newText)
	if err == nil && !replaced {
		return errNotSignedIn
	}
	return err
}

func (s session) claimed() session {
	s.ClaimedUntil = clock() + claimFor.Seconds()
	return s
}

func (s session) text() string {
	text, err := json.Marshal(s)
	if err != nil {
		panic(err) // it has only texts and numbers
	}
	return string(text)
}

func parseSession(text string) (session, bool) {
	var s session
	if err := json.Unmarshal([]byte(text), &s); err != nil || s.User.ID == 0 || s.RefreshToken == "" {
		slog.Error("teppen-auth: a session in the session store cannot be read") // without the text: it is a secret
		return session{}, false
	}
	return s, true
}

// includesAll compares lists separated by spaces.
func includesAll(asked, needed string) bool {
	had := strings.Fields(asked)
	return !slices.ContainsFunc(strings.Fields(needed), func(one string) bool { return !slices.Contains(had, one) })
}

func clock() float64 { return float64(time.Now().UnixMilli()) / 1000 }

// storeKey is only the hash: who reads the store cannot take over a session.
func storeKey(id string) string {
	hash := sha256.Sum256([]byte(id))
	return hex.EncodeToString(hash[:])
}

func random(bytes int) string {
	b := make([]byte, bytes)
	_, _ = rand.Read(b) // never fails
	return base64.RawURLEncoding.EncodeToString(b)
}
