// Package value holds the site value objects. It must not import other packages under domain/internal.
package value

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

var ErrInvalidID = errors.New("サイトの ID が正しくありません")

// ID is issued by the repository and is always >= 1.
type ID struct{ value int64 }

func NewID(v int64) (ID, error) {
	if v <= 0 {
		return ID{}, ErrInvalidID
	}
	return ID{value: v}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreID(v int64) ID { return ID{value: v} }

func (id ID) Int64() int64 { return id.value }

func (id ID) IsZero() bool { return id.value <= 0 }

var ErrInvalidURL = errors.New("URL の形式が正しくありません")

// urlMaxLength is pydantic's limit for AnyHttpUrl.
const urlMaxLength = 2083

// URL is an absolute http or https URL, normalized like pydantic's AnyHttpUrl in the Python version:
// lower-case scheme and host, no default port, and "/" for an empty path. Query and fragment are kept.
// Two URLs that normalize to the same string are the same site.
type URL struct{ value string }

func NewURL(s string) (URL, error) {
	if s == "" || len(s) > urlMaxLength || strings.ContainsAny(s, " \t\r\n") {
		return URL{}, ErrInvalidURL
	}
	u, err := url.Parse(s)
	if err != nil {
		return URL{}, ErrInvalidURL
	}
	u.Scheme = strings.ToLower(u.Scheme)
	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.Opaque != "" {
		return URL{}, ErrInvalidURL
	}
	host, port := strings.ToLower(u.Hostname()), u.Port()
	if (u.Scheme == "http" && port == "80") || (u.Scheme == "https" && port == "443") {
		port = ""
	}
	if port != "" {
		host = net.JoinHostPort(host, port)
	} else if strings.Contains(host, ":") {
		host = "[" + host + "]" // IPv6
	}
	u.Host = host
	if u.Path == "" {
		u.Path = "/"
	}
	return URL{value: u.String()}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreURL(s string) URL { return URL{value: s} }

func (u URL) String() string { return u.value }

func (u URL) IsZero() bool { return u.value == "" }

// OpenGraph is the Open Graph metadata read from a site's page. Missing properties are nil.
// It is a copy of what the page says, so its fields stay plain values.
type OpenGraph struct {
	Title       *string
	Description *string
	Image       *string
	SiteName    *string
}

var ErrInvalidAccountID = errors.New("アカウントの ID が正しくありません")

type AccountID struct{ value int64 }

func NewAccountID(v int64) (AccountID, error) {
	if v <= 0 {
		return AccountID{}, ErrInvalidAccountID
	}
	return AccountID{value: v}, nil
}

func (a AccountID) Int64() int64 { return a.value }
