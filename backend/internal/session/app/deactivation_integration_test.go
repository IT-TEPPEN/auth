//go:build integration

package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/session/app"
)

// A deactivated account gets no tokens, for this application or another (ADR-013).
func TestDeactivatedAccountGetsNoTokens(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)
	if _, err := svc.Issue(ctx, 9); !errors.Is(err, app.ErrRefreshSessionNotFound) {
		t.Errorf("Issue: err = %v", err)
	}
	if _, err := svc.IssueForApplication(ctx, 9, "app.example.com"); !errors.Is(err, app.ErrRefreshSessionNotFound) {
		t.Errorf("IssueForApplication: err = %v", err)
	}
}

func TestRevokeAllEndsEverySessionOfTheAccount(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)
	own, err := svc.Issue(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	other, err := svc.IssueForApplication(ctx, 7, "app.example.com")
	if err != nil {
		t.Fatal(err)
	}
	someoneElse, err := svc.Issue(ctx, 8)
	if err != nil {
		t.Fatal(err)
	}

	n, err := svc.RevokeAll(ctx, 7)
	if err != nil || n != 2 {
		t.Fatalf("RevokeAll = %d, %v", n, err)
	}
	if _, err := svc.Refresh(ctx, own.RefreshToken); !errors.Is(err, app.ErrRefreshSessionNotFound) {
		t.Errorf("この画面のセッション: err = %v", err)
	}
	if _, err := svc.RefreshForApplication(ctx, other.RefreshToken, "app.example.com"); !errors.Is(err, app.ErrRefreshSessionNotFound) {
		t.Errorf("他アプリのセッション: err = %v", err)
	}
	if _, err := svc.Refresh(ctx, someoneElse.RefreshToken); err != nil {
		t.Errorf("ほかのユーザーのセッションまで取り消しました: %v", err)
	}
}
