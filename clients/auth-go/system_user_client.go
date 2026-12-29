package teppenauth

import (
	"context"
	"io"
	"net/http"
)

// systemUserTransport sends requests with the token, which it gets a new one of once if it is refused.
// It sends nothing if there is no token: a request without one would hide a wrong setting.
type systemUserTransport struct {
	token func() (*systemUserToken, error)
	base  http.RoundTripper
}

func (t *systemUserTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if leavesTheAPI(req) {
		return t.base.RoundTrip(req)
	}
	token, used, err := t.get(req.Context())
	if err != nil {
		closeBody(req)
		return nil, err
	}
	res, err := t.base.RoundTrip(with(req, used))
	if err != nil || res.StatusCode != http.StatusUnauthorized {
		return res, err
	}
	token.discard(used)
	again := req.Clone(req.Context())
	if req.Body != nil && req.Body != http.NoBody {
		if req.GetBody == nil {
			return res, nil // the body can be read only once
		}
		if again.Body, err = req.GetBody(); err != nil {
			return res, nil
		}
	}
	renewed, err := token.get(req.Context())
	// Read to the end, so that the connection can be used again.
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16))
	_ = res.Body.Close()
	if err != nil {
		closeBody(again)
		return nil, err
	}
	return t.base.RoundTrip(with(again, renewed))
}

func (t *systemUserTransport) get(ctx context.Context) (*systemUserToken, string, error) {
	token, err := t.token()
	if err != nil {
		return nil, "", err
	}
	used, err := token.get(ctx)
	return token, used, err
}

// leavesTheAPI: a redirect led to another host, which may not see the token.
func leavesTheAPI(req *http.Request) bool {
	first := req
	for first.Response != nil && first.Response.Request != nil {
		first = first.Response.Request
	}
	return first.URL.Scheme != req.URL.Scheme || first.URL.Host != req.URL.Host
}

// with is a copy: a RoundTripper may not change the request.
func with(req *http.Request, token string) *http.Request {
	sent := req.Clone(req.Context())
	sent.Header.Set("Authorization", "Bearer "+token)
	return sent
}

func closeBody(req *http.Request) {
	if req.Body != nil {
		_ = req.Body.Close()
	}
}
