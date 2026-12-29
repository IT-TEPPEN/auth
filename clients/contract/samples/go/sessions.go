// Package samples is what the sample apps in Go share.
package samples

import (
	"context"
	"database/sql"
	"errors"
	"time"

	_ "modernc.org/sqlite"
)

// Sessions is a teppenauth.SessionStore.
type Sessions struct{ db *sql.DB }

func OpenSessions(path string) (Sessions, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(10000)")
	return Sessions{db}, err
}

func (s Sessions) Read(ctx context.Context, key string) (value string, found bool, err error) {
	err = s.db.QueryRowContext(ctx, "SELECT value FROM app_sessions WHERE key = ?", key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return value, err == nil, err
}

func (s Sessions) Add(ctx context.Context, key, value string, expiresAt time.Time) error {
	insert := "INSERT INTO app_sessions (key, value, expires_at) VALUES (?, ?, ?)"
	_, err := s.db.ExecContext(ctx, insert, key, value, expiresAt.Unix())
	return err
}

func (s Sessions) Replace(ctx context.Context, key, oldValue, newValue string) (replaced bool, err error) {
	update := "UPDATE app_sessions SET value = ? WHERE key = ? AND value = ?"
	res, err := s.db.ExecContext(ctx, update, newValue, key, oldValue)
	if err != nil {
		return false, err
	}
	rows, err := res.RowsAffected()
	return rows == 1, err
}

func (s Sessions) Delete(ctx context.Context, key string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM app_sessions WHERE key = ?", key)
	return err
}
