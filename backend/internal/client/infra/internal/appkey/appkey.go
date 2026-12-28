// Package appkey reads the public key an app wants to be approved with (ADR-026 §8): from under the
// app's URL, or as its owner pasted it.
package appkey

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"

	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/jwk"
)

const (
	requestTimeout = 5 * time.Second
	maxBytes       = 64 << 10
)

// awsMetadataV6 is the cloud's metadata service, which over IPv4 is link-local.
var awsMetadataV6 = netip.MustParseAddr("fd00:ec2::254")

// HTTPAppKeys requests URLs people registered, so it must not become a way to look into the network:
// it reads one fixed path, follows no redirect, and does not connect to the auth app's own host or to
// link-local addresses, whatever the name resolves to.
type HTTPAppKeys struct{ client *http.Client }

var _ clientapp.AppKeyPort = (*HTTPAppKeys)(nil)

// NewHTTPAppKeys: loopback allows apps on the auth app's own host, for development.
func NewHTTPAppKeys(loopback bool) *HTTPAppKeys {
	dialer := &net.Dialer{Control: func(_, address string, _ syscall.RawConn) error {
		to, err := netip.ParseAddrPort(address)
		if err != nil {
			return err
		}
		if !allowed(to.Addr(), loopback) {
			return fmt.Errorf("%s is not allowed", to.Addr())
		}
		return nil
	}}
	return &HTTPAppKeys{client: &http.Client{
		Timeout: requestTimeout,
		// No Proxy: a proxy would connect in our place, past the check above.
		Transport:     &http.Transport{DialContext: dialer.DialContext, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func allowed(ip netip.Addr, loopback bool) bool {
	ip = ip.Unmap().WithZone("")
	switch {
	case ip.IsLoopback():
		return loopback
	case ip.IsUnspecified(), ip.IsMulticast(), ip.IsLinkLocalUnicast(), ip == awsMetadataV6:
		return false
	}
	return true
}

func (k *HTTPAppKeys) FetchFrom(ctx context.Context, url domain.AppURL) (_ domain.PublicKey, err error) {
	defer derrors.Wrap(&err, "client.HTTPAppKeys.FetchFrom")
	key, err := k.fetch(ctx, url.String()+domain.AppKeyPath)
	if err != nil {
		// Only the log says why: the person who asked could learn about the network from it.
		slog.WarnContext(ctx, "アプリの公開鍵を取れませんでした", slog.String("url", url.String()), slog.Any("error", err))
		return domain.PublicKey{}, fmt.Errorf("%w: %v", clientapp.ErrAppKeyNotFetched, err)
	}
	return key, nil
}

func (k *HTTPAppKeys) fetch(ctx context.Context, url string) (domain.PublicKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return domain.PublicKey{}, err
	}
	res, err := k.client.Do(req)
	if err != nil {
		return domain.PublicKey{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return domain.PublicKey{}, fmt.Errorf("status %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err != nil {
		return domain.PublicKey{}, err
	}
	if len(body) > maxBytes {
		return domain.PublicKey{}, errors.New("too long")
	}
	var set struct {
		Keys []json.RawMessage `json:"keys"`
	}
	if err := json.Unmarshal(body, &set); err != nil {
		return domain.PublicKey{}, err
	}
	if len(set.Keys) != 1 {
		return domain.PublicKey{}, fmt.Errorf("%d keys", len(set.Keys))
	}
	return read(set.Keys[0])
}

func (k *HTTPAppKeys) Read(_ context.Context, pasted string) (_ domain.PublicKey, err error) {
	defer derrors.Wrap(&err, "client.HTTPAppKeys.Read")
	key, err := read([]byte(pasted))
	if err != nil {
		return domain.PublicKey{}, fmt.Errorf("%w: %v", domain.ErrInvalidPublicKey, err)
	}
	return key, nil
}

func read(raw []byte) (domain.PublicKey, error) {
	_, canonical, err := jwk.Parse(raw)
	if err != nil {
		return domain.PublicKey{}, err
	}
	return domain.NewPublicKey(string(canonical), jwk.Thumbprint(canonical))
}
