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

// AuthAppError: the auth app gave no answer the app can use.
type AuthAppError struct {
	// RefusedWith is the error code (RFC 6749 §5.2), if it gave one.
	RefusedWith string
	cause       error
}

func (e *AuthAppError) Error() string {
	if e.RefusedWith != "" {
		return "the auth app refused: " + e.RefusedWith + ": " + e.cause.Error()
	}
	return "the auth app gave no answer to use: " + e.cause.Error()
}

func (e *AuthAppError) Unwrap() error { return e.cause }

func refusedWith(err error, code string) bool {
	var refused *AuthAppError
	return errors.As(err, &refused) && refused.RefusedWith == code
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
		return &AuthAppError{cause: err}
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return &AuthAppError{cause: err}
	}
	if res.StatusCode != http.StatusOK {
		var refused struct {
			Error       string `json:"error"`
			Description string `json:"error_description"`
		}
		_ = json.Unmarshal(body, &refused) // the status tells enough
		if res.StatusCode < 500 && refused.Error != "" {
			return &AuthAppError{RefusedWith: refused.Error, cause: errors.New(refused.Description)}
		}
		return &AuthAppError{cause: fmt.Errorf("status %d", res.StatusCode)}
	}
	if json.Unmarshal(body, answer) != nil {
		return &AuthAppError{cause: errors.New("not the JSON it should be")}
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
		return issuedToken{}, &AuthAppError{cause: errors.New("no token, or without expires_in")}
	}
	return issuedToken{token: t.AccessToken, lasts: time.Duration(t.ExpiresIn) * time.Second}, nil
}
