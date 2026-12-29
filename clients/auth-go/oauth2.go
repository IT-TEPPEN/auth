package teppenauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// authAppError: the auth app gave no answer the app can use.
type authAppError struct {
	refusedWith string // the error code (RFC 6749 §5.2), if it gave one
	cause       error
}

func (e *authAppError) Error() string {
	if e.refusedWith != "" {
		return "the auth app refused: " + e.refusedWith + ": " + e.cause.Error()
	}
	return "the auth app gave no answer to use: " + e.cause.Error()
}

func (e *authAppError) Unwrap() error { return e.cause }

func refusedWith(err error, code string) bool {
	var refused *authAppError
	return errors.As(err, &refused) && refused.refusedWith == code
}

// oauth2Endpoints are those of the auth app under /oauth2.
type oauth2Endpoints struct {
	issuerURL string
	client    *http.Client
}

func newOAuth2Endpoints(issuerURL string) *oauth2Endpoints {
	return &oauth2Endpoints{issuerURL: issuerURL, client: newHTTPClient(10 * time.Second)}
}

// post writes the answer to answer. The authorization may be "".
func (e *oauth2Endpoints) post(ctx context.Context, path, authorization string, form url.Values, answer any) error {
	body := strings.NewReader(form.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.issuerURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return e.ask(req, authorization, answer)
}

func (e *oauth2Endpoints) get(ctx context.Context, path, authorization string, answer any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.issuerURL+path, nil)
	if err != nil {
		return err
	}
	return e.ask(req, authorization, answer)
}

// ask: no error quotes a right answer, which can hold tokens.
func (e *oauth2Endpoints) ask(req *http.Request, authorization string, answer any) error {
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	res, err := e.client.Do(req)
	if err != nil {
		return &authAppError{cause: err}
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return &authAppError{cause: err}
	}
	if res.StatusCode != http.StatusOK {
		var refused struct {
			Error       string `json:"error"`
			Description string `json:"error_description"`
		}
		_ = json.Unmarshal(body, &refused) // the status tells enough
		if res.StatusCode < 500 && refused.Error != "" {
			return &authAppError{refusedWith: refused.Error, cause: errors.New(refused.Description)}
		}
		return &authAppError{cause: fmt.Errorf("status %d", res.StatusCode)}
	}
	if json.Unmarshal(body, answer) != nil {
		return &authAppError{cause: errors.New("not the JSON it should be")}
	}
	return nil
}

// issuedToken is one for an API.
type issuedToken struct {
	token string
	lasts time.Duration
}

type tokenAnswer struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

func (t tokenAnswer) issued() (issuedToken, error) {
	if t.AccessToken == "" || t.ExpiresIn == 0 {
		return issuedToken{}, &authAppError{cause: errors.New("no token, or without expires_in")}
	}
	return issuedToken{token: t.AccessToken, lasts: time.Duration(t.ExpiresIn) * time.Second}, nil
}
