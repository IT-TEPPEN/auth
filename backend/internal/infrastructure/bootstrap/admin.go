// Package bootstrap は、サーバーの起動時に必要なデータを用意する。
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/infrastructure/password"
)

// 管理者のユーザー情報。Python 版と同じ値にする。
const (
	adminEmployeeNum = "admin"
	adminLastName    = "admin"
	adminFirstName   = "admin"
)

// adminLockKey は、複数のサーバーが同時に管理者を作らないためのロックの番号。
const adminLockKey = 0x617574685f61646d // "auth_adm"

// AdminResult は EnsureAdmin で作ったもの。
type AdminResult struct {
	AccountCreated bool
	ProfileCreated bool
}

// EnsureAdmin は、管理者がいなければ作る（Python 版の起動時の処理と同じ）。
//
//   - email のアカウントがなければ、メールアドレス検証済みで作る
//   - そのアカウントにユーザー情報がなければ、「admin」で作り、管理者にする
//
// すでにあるものは変更しない（パスワードも上書きしない）。
func EnsureAdmin(ctx context.Context, pool *pgxpool.Pool, email, plainPassword string) (AdminResult, error) {
	var result AdminResult
	if email == "" {
		return result, nil
	}

	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(adminLockKey)); err != nil {
			return err
		}

		var userID int64
		err := tx.QueryRow(ctx, "SELECT id FROM users WHERE email = $1", email).Scan(&userID)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			if plainPassword == "" {
				return errors.New("管理者のパスワード（APP_ADMIN_PASSWORD）が設定されていません")
			}
			hash, err := password.Hash(plainPassword)
			if err != nil {
				return err
			}
			if err := tx.QueryRow(ctx,
				`INSERT INTO users (email, email_verified, password_hash, is_admin)
				 VALUES ($1, true, $2, true) RETURNING id`, email, hash).Scan(&userID); err != nil {
				return err
			}
			result.AccountCreated = true
		case err != nil:
			return err
		}

		var hasProfile bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM user_profiles WHERE user_id = $1)", userID).Scan(&hasProfile); err != nil {
			return err
		}
		if !hasProfile {
			if _, err := tx.Exec(ctx,
				`INSERT INTO user_profiles (user_id, employee_num, last_name, first_name)
				 VALUES ($1, $2, $3, $4)`, userID, adminEmployeeNum, adminLastName, adminFirstName); err != nil {
				return fmt.Errorf("管理者のユーザー情報を作れません: %w", err)
			}
			if _, err := tx.Exec(ctx, "UPDATE users SET is_admin = true, updated_at = now() WHERE id = $1", userID); err != nil {
				return err
			}
			result.ProfileCreated = true
		}
		return nil
	})
	if err != nil {
		return AdminResult{}, err
	}
	if result.AccountCreated {
		log.Printf("管理者のアカウントを作りました: %s", email)
	}
	if result.ProfileCreated {
		log.Printf("管理者のユーザー情報を作りました: %s", email)
	}
	return result, nil
}
