//go:build integration

package token

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/infrastructure/database"
	"github.com/IT-TEPPEN/auth/internal/testutil/pgtest"
)

var pg *pgtest.Server

func TestMain(m *testing.M) {
	ctx := context.Background()
	var err error
	if pg, err = pgtest.Start(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	pg.Stop(ctx)
	os.Exit(code)
}

func newDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

// clock は、テストで時刻を進めるための時計。
type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func newManager(pool *pgxpool.Pool, c *clock) *Manager {
	keys := NewKeys(pool, AccessToken, time.Hour, 30*time.Minute)
	keys.now = c.now
	m := NewManager(keys, "http://issuer", 30*time.Minute)
	m.now = c.now
	return m
}

func TestEncodeAndDecode(t *testing.T) {
	ctx := context.Background()
	c := &clock{t: time.Now()}
	m := newManager(newDB(t), c)

	raw, err := m.Encode(ctx, Claims{"id": 1, "aud": "authentication"})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := m.Decode(ctx, raw, DecodeOptions{Audience: "authentication"})
	if err != nil {
		t.Fatal(err)
	}
	if claims["iss"] != "http://issuer" || claims["token_type"] != "access_token" || claims["jti"] == "" {
		t.Errorf("claims = %v", claims)
	}
	if _, err := m.Decode(ctx, raw, DecodeOptions{Audience: "other"}); !errors.Is(err, ErrInvalidAudience) {
		t.Errorf("別の aud: err = %v", err)
	}

	c.t = c.t.Add(31 * time.Minute)
	if _, err := m.Decode(ctx, raw, DecodeOptions{Audience: "authentication"}); !errors.Is(err, ErrExpired) {
		t.Errorf("期限切れ: err = %v", err)
	}
}

func TestOtherServerCanVerify(t *testing.T) {
	ctx := context.Background()
	pool := newDB(t)
	c := &clock{t: time.Now()}
	raw, err := newManager(pool, c).Encode(ctx, Claims{"id": 1})
	if err != nil {
		t.Fatal(err)
	}

	// 別のサーバー（または再起動後）は、保存された公開鍵で検証する
	if _, err := newManager(pool, c).Decode(ctx, raw, DecodeOptions{}); err != nil {
		t.Errorf("err = %v", err)
	}
}

func TestKeyRotation(t *testing.T) {
	ctx := context.Background()
	pool := newDB(t)
	c := &clock{t: time.Now()}
	m := newManager(pool, c)

	old, _ := m.Encode(ctx, Claims{"id": 1})
	c.t = c.t.Add(time.Hour + time.Second) // 鍵を作り直す時期を過ぎる
	newer, _ := m.Encode(ctx, Claims{"id": 1})

	if kidOf(t, old) == kidOf(t, newer) {
		t.Fatal("鍵が作り直されていません")
	}
	// 作り直した直前に発行したトークンも、有効期限までは検証できる
	if _, err := m.Decode(ctx, old, DecodeOptions{}); err != nil && !errors.Is(err, ErrExpired) {
		t.Errorf("古い鍵のトークン: err = %v", err)
	}
	jwks, err := m.Keys().JWKS(ctx)
	if err != nil || len(jwks) != 2 {
		t.Errorf("jwks = %v, err = %v", jwks, err)
	}

	// 古い鍵の期限（作成から 1 時間 + トークンの有効期間 30 分）を過ぎると、JWKS に出さず、検証にも使わない
	c.t = c.t.Add(31 * time.Minute)
	jwks, _ = m.Keys().JWKS(ctx)
	if len(jwks) != 1 || jwks[0].Kid != kidOf(t, newer) {
		t.Errorf("jwks = %v", jwks)
	}
	if _, err := m.Decode(ctx, old, DecodeOptions{}); !errors.Is(err, ErrUnknownKey) {
		t.Errorf("期限切れの鍵: err = %v", err)
	}
	for _, k := range jwks {
		if k.Use != "sig" || k.Kty != "RSA" || k.Alg != "RS256" || k.N == "" || k.E != "AQAB" {
			t.Errorf("jwk = %+v", k)
		}
	}
}

func TestDecodeRejectsTampered(t *testing.T) {
	ctx := context.Background()
	m := newManager(newDB(t), &clock{t: time.Now()})
	raw, _ := m.Encode(ctx, Claims{"id": 1})

	for name, bad := range map[string]string{
		"署名の改ざん": raw[:len(raw)-4] + "AAAA",
		"形式が不正":  "not-a-jwt",
		"空":      "",
	} {
		_, err := m.Decode(ctx, bad, DecodeOptions{})
		if err == nil {
			t.Errorf("%s: 検証できてしまいました", name)
		}
	}
}

func kidOf(t *testing.T, raw string) string {
	t.Helper()
	claims, err := DecodeUnverified(raw)
	if err != nil || claims == nil {
		t.Fatal(err)
	}
	tok, _, err := jwtParser.ParseUnverified(raw, Claims{})
	if err != nil {
		t.Fatal(err)
	}
	kid, _ := tok.Header["kid"].(string)
	return kid
}
