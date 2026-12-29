// Package teppenauth decides who gets in to an app with the IT-TEPPEN auth app: people who sign in, and
// other apps that call its API, as clients/contract/README.md says.
package teppenauth

import (
	"context"
	"errors"
	"net/http"
	"os"
	"slices"
	"sync"
)

// Options: the rest of the settings are environment variables.
type Options struct {
	// SessionStore is for people to sign in to this app.
	SessionStore SessionStore
	// KeyStore is for the approval of this app, which it needs to go on to other apps for those who come
	// from one, and to call them as a system user of its own.
	KeyStore KeyStore
	// OtherAPIs are those a Person who signs in can have tokens for.
	OtherAPIs []OtherAPI
}

// Auth lets in to each part of the app those it names, and nobody else.
type Auth struct {
	signIn           *signIn           // nil without a SessionStore
	callerAPITokens  *callerAPITokens  // nil without a KeyStore
	systemUserTokens *systemUserTokens // nil without a KeyStore
	accessTokens     func() (*accessTokens, error)
	routes           []Route
}

func New(options Options) (*Auth, error) {
	auth := &Auth{accessTokens: sync.OnceValues(accessTokensFromEnvironment)}
	if options.SessionStore != nil {
		settings, err := signInSettingsFromEnvironment()
		if err != nil {
			return nil, err
		}
		if auth.signIn, err = newSignIn(settings, options.SessionStore, options.OtherAPIs); err != nil {
			return nil, err
		}
		auth.routes = append(auth.routes, auth.signIn.routes()...)
	}
	if options.KeyStore != nil {
		app, err := registeredAppFromEnvironment(options.KeyStore)
		if err != nil {
			return nil, err
		}
		auth.callerAPITokens = newCallerAPITokens(app)
		auth.systemUserTokens = newSystemUserTokens(app)
		auth.routes = append(auth.routes, setupPage{app}.routes()...)
	}
	return auth, nil
}

// Route is what the app serves right under its URL.
type Route struct {
	Method, Path string
	Handler      http.HandlerFunc
}

func (a *Auth) Routes() []Route { return slices.Clone(a.routes) }

func (a *Auth) AddRoutes(mux *http.ServeMux) {
	for _, route := range a.routes {
		mux.Handle(route.Method+" "+route.Path, route.Handler)
	}
}

// AuthorizePerson lets in people who use this app themselves. With scopes it also lets in those another
// app calls for, if its token has all of the scopes.
//
// Like the other Authorize methods it is for when the app starts, and panics if it lacks a setting.
func (a *Auth) AuthorizePerson(scopes ...string) func(HandlerFor[Person]) http.Handler {
	if len(scopes) == 0 {
		a.mustHaveSignIn()
		return authorize(a, a.signedIn)
	}
	tokens := a.mustHaveAccessTokens(scopes)
	return authorize(a, func(r *http.Request) (Person, error) {
		if a.usesThisApp(r) {
			return a.signedIn(r)
		}
		who, err := a.caller(tokens, r, scopes)
		if err != nil {
			return Person{}, err
		}
		person, ok := who.(Person)
		if !ok {
			return Person{}, &Refusal{http.StatusForbidden, "この API は、システムユーザーとしては呼べません。人の代わりに呼んでください。", ""}
		}
		return person, nil
	})
}

// AuthorizeSystemUser lets in the system users of other apps, if the token has all of the scopes.
func (a *Auth) AuthorizeSystemUser(scope string, more ...string) func(HandlerFor[SystemUser]) http.Handler {
	scopes := append([]string{scope}, more...)
	tokens := a.mustHaveAccessTokens(scopes)
	return authorize(a, func(r *http.Request) (SystemUser, error) {
		who, err := a.caller(tokens, r, scopes)
		if err != nil {
			return SystemUser{}, err
		}
		systemUser, ok := who.(SystemUser)
		if !ok {
			return SystemUser{}, &Refusal{http.StatusForbidden, "この API は、人の代わりには呼べません。システムユーザーとして呼んでください。", ""}
		}
		return systemUser, nil
	})
}

// AuthorizePersonOrSystemUser lets in whom AuthorizePerson or AuthorizeSystemUser would.
func (a *Auth) AuthorizePersonOrSystemUser(scope string, more ...string) func(HandlerFor[Who]) http.Handler {
	scopes := append([]string{scope}, more...)
	tokens := a.mustHaveAccessTokens(scopes)
	return authorize(a, func(r *http.Request) (Who, error) {
		if a.usesThisApp(r) {
			return a.signedIn(r)
		}
		return a.caller(tokens, r, scopes)
	})
}

func authorize[W Who](a *Auth, who func(*http.Request) (W, error)) func(HandlerFor[W]) http.Handler {
	return func(handler HandlerFor[W]) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			letIn, err := who(r)
			if err != nil {
				a.Refuse(w, r, err)
				return
			}
			handler(letIn, w, r)
		})
	}
}

// RequireSignIn lets nobody in without signing in, and sends who opens a page to sign in. It is for a
// whole app; Routes stay open.
func (a *Auth) RequireSignIn(next http.Handler) http.Handler {
	a.mustHaveSignIn()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !slices.ContainsFunc(a.routes, func(route Route) bool { return route.Path == r.URL.Path }) {
			if _, err := a.signIn.session(r, ""); err != nil {
				a.Refuse(w, r, err)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// Refuse answers a request that may not go on, with the error of Person.TokenFor. Who opens a page
// without being signed in is sent to sign in.
func (a *Auth) Refuse(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errSignInFirst) && r.Method == http.MethodGet && showsAPage(r) {
		redirect(w, r, a.signIn.url(r.RequestURI)) // not r.URL, which http.StripPrefix changes
		return
	}
	refuse(w, err)
}

// ClientAsSystemUser is for the API of another app: it calls it as the system user of this app that
// AUTH_SYSTEM_USER_ID names. apiIdentifier is the identifier of that API, as the auth app shows it.
func (a *Auth) ClientAsSystemUser(apiIdentifier string) *http.Client {
	return a.ClientAs(os.Getenv("AUTH_SYSTEM_USER_ID"), apiIdentifier)
}

// ClientAs is ClientAsSystemUser for another system user of this app.
func (a *Auth) ClientAs(systemUserID, apiIdentifier string) *http.Client {
	return &http.Client{Transport: &systemUserTransport{base: http.DefaultTransport, token: func() (*systemUserToken, error) {
		if a.systemUserTokens == nil {
			return nil, errors.New("システムユーザーとして API を呼ぶには、アプリの鍵の置き場（KeyStore）が必要です")
		}
		// Refused only when it is used: an app has none until it has run and been approved.
		if systemUserID == "" {
			return nil, errors.New("API を呼ぶには、環境変数 AUTH_SYSTEM_USER_ID が必要です。認証アプリのアプリの画面で作ったシステムユーザーの ID を設定してください")
		}
		return a.systemUserTokens.of(systemUserID, apiIdentifier), nil
	}}}
}

// usesThisApp: a token is never made up for by a sign-in, as the app that sent it must learn that it is
// wrong.
func (a *Auth) usesThisApp(r *http.Request) bool {
	_, hasToken := bearerToken(r)
	return !hasToken && a.signIn != nil
}

func (a *Auth) signedIn(r *http.Request) (Person, error) {
	current, err := a.signIn.session(r, "")
	if err != nil {
		return Person{}, err
	}
	return Person{
		ID: current.User.ID, Profile: &current.User,
		tokenFor: func(ctx context.Context, api OtherAPI) (string, error) {
			return a.signIn.apiToken(r.WithContext(ctx), api)
		},
	}, nil
}

func (a *Auth) caller(tokens *accessTokens, r *http.Request, scopes []string) (Who, error) {
	token, _ := bearerToken(r)
	caller, err := tokens.caller(token, scopes)
	if err != nil {
		return nil, err
	}
	if caller.systemUserID != "" {
		return SystemUser{ID: caller.systemUserID, ClientID: caller.clientID, Scopes: caller.scopes, JTI: caller.jti}, nil
	}
	return Person{
		ID: caller.userID, ClientID: caller.clientID, Scopes: caller.scopes, JTI: caller.jti,
		tokenFor: func(ctx context.Context, api OtherAPI) (string, error) {
			if a.callerAPITokens == nil {
				return "", errors.New("ほかのアプリから来た人として次の API を呼ぶには、アプリの鍵の置き場（KeyStore）が必要です")
			}
			return a.callerAPITokens.get(ctx, token, api)
		},
	}, nil
}

func (a *Auth) mustHaveSignIn() {
	if a.signIn == nil {
		panic("teppenauth: 画面から来た人を通すには、サインイン状態の置き場（SessionStore）が必要です")
	}
}

func (a *Auth) mustHaveAccessTokens(scopes []string) *accessTokens {
	if slices.Contains(scopes, "") {
		panic("teppenauth: 空のスコープは書けません")
	}
	tokens, err := a.accessTokens()
	if err != nil {
		panic("teppenauth: " + err.Error())
	}
	return tokens
}
