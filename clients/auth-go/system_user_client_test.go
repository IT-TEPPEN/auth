package teppenauth

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// That the auth app gives the tokens is tested through the frameworks in clients/contract.

// issuer gives token-1, token-2 and so on.
type issuer struct {
	mu    sync.Mutex
	given int
	fails bool
}

func (i *issuer) issue(context.Context) (issuedToken, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.fails {
		return issuedToken{}, errors.New("not approved")
	}
	i.given++
	return issuedToken{token: "token-" + strconv.Itoa(i.given), lasts: time.Hour}, nil
}

func (i *issuer) client() *http.Client {
	token := &systemUserToken{issue: i.issue}
	get := func() (*systemUserToken, error) { return token, nil }
	return &http.Client{Transport: &systemUserTransport{token: get, base: http.DefaultTransport}}
}

// api refuses the tokens in refused, and answers the others with the body of the request.
type api struct {
	*httptest.Server
	mu      sync.Mutex
	refused []string
	sent    []string
}

func newAPI(t *testing.T, refused ...string) *api {
	a := &api{refused: refused}
	a.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		a.mu.Lock()
		a.sent = append(a.sent, token)
		a.mu.Unlock()
		if slices.Contains(a.refused, token) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = io.Copy(w, r.Body)
	}))
	t.Cleanup(a.Close)
	return a
}

func answer(t *testing.T) func(*http.Response, error) (int, string) {
	return func(res *http.Response, err error) (int, string) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		return res.StatusCode, string(must[[]byte](t)(io.ReadAll(res.Body)))
	}
}

func TestUsesOneTokenUntilJustBeforeItExpires(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		token, ctx := &systemUserToken{issue: (&issuer{}).issue}, context.Background()
		expect := func(want string) {
			t.Helper()
			var all sync.WaitGroup
			for range 3 {
				all.Go(func() {
					if got, err := token.get(ctx); got != want || err != nil {
						t.Errorf("token = %q, %v, want %q", got, err, want)
					}
				})
			}
			all.Wait()
		}
		expect("token-1")
		time.Sleep(time.Hour - 61*time.Second)
		expect("token-1")
		time.Sleep(time.Second)
		expect("token-2")
	})
}

func TestSendsTheSameRequestAgainWithANewToken(t *testing.T) {
	stock := newAPI(t, "token-1")
	client := (&issuer{}).client()

	status, body := answer(t)(client.Post(stock.URL, "text/plain", strings.NewReader("new")))

	if status != http.StatusOK || body != "new" || !slices.Equal(stock.sent, []string{"token-1", "token-2"}) {
		t.Errorf("answer = %d %q after %v", status, body, stock.sent)
	}
}

func TestABodyThatCanBeReadOnlyOnceIsNotSentAgain(t *testing.T) {
	stock := newAPI(t, "token-1")
	client := (&issuer{}).client()
	once := func() io.Reader { return io.LimitReader(strings.NewReader("new"), 3) }

	first, _ := answer(t)(client.Post(stock.URL, "text/plain", once()))
	second, body := answer(t)(client.Post(stock.URL, "text/plain", once()))

	if first != http.StatusUnauthorized || second != http.StatusOK || body != "new" {
		t.Errorf("answers = %d, %d %q", first, second, body)
	}
}

func TestGivesUpAfterOneMoreTry(t *testing.T) {
	stock := newAPI(t, "token-1", "token-2")

	status, _ := answer(t)((&issuer{}).client().Get(stock.URL))

	if status != http.StatusUnauthorized || len(stock.sent) != 2 {
		t.Errorf("answer = %d after %v", status, stock.sent)
	}
}

func TestAnotherHostDoesNotSeeTheToken(t *testing.T) {
	elsewhere := newAPI(t, "")
	stock := httptest.NewServer(http.RedirectHandler(elsewhere.URL, http.StatusFound))
	defer stock.Close()
	tokens := &issuer{}

	status, _ := answer(t)(tokens.client().Get(stock.URL))

	if status != http.StatusUnauthorized || !slices.Equal(elsewhere.sent, []string{""}) || tokens.given != 1 {
		t.Errorf("answer = %d after %q, with %d tokens", status, elsewhere.sent, tokens.given)
	}
}

func TestSendsNothingWithoutATokenAndAsksAgainTheNextTime(t *testing.T) {
	stock, tokens := newAPI(t), &issuer{fails: true}
	client := tokens.client()

	if res, err := client.Get(stock.URL); err == nil {
		_ = res.Body.Close()
		t.Error("a request is sent")
	}
	tokens.fails = false
	status, _ := answer(t)(client.Get(stock.URL))

	if status != http.StatusOK || !slices.Equal(stock.sent, []string{"token-1"}) {
		t.Errorf("answer = %d after %q", status, stock.sent)
	}
}
