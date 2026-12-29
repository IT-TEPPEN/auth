//go:build integration

package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

func TestADailyJobRunsAgainUntilItIsDone(t *testing.T) {
	ctx := context.Background()
	pool := pg.ConnectOnce(t, pg.NewDatabase(t))
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	jobs := NewPostgresDailyJobs(database.NewDB(pool))
	day := time.Date(2027, 1, 1, 0, 30, 0, 0, time.UTC)
	ran := func(now time.Time, result error) bool {
		t.Helper()
		var did bool
		err := jobs.RunOnce(ctx, "job", now, func(ctx context.Context) error {
			did = true
			// The job takes the only connection, and no other server runs it meanwhile.
			if err := jobs.RunOnce(ctx, "job", now, func(context.Context) error {
				t.Error("run at the same time")
				return nil
			}); err != nil {
				t.Error(err)
			}
			return result
		})
		if !errors.Is(err, result) {
			t.Errorf("RunOnce = %v, want %v", err, result)
		}
		return did
	}
	if !ran(day, errors.New("failed")) || !ran(day, nil) || ran(day.Add(time.Hour), nil) {
		t.Error("a day: not once more after a failure, or again after a success")
	}
	if !ran(day.AddDate(0, 0, 1), nil) {
		t.Error("the next day: not run")
	}

	// A server that stopped without a word is replaced once its time is up.
	next := day.AddDate(0, 0, 2)
	if _, err := pool.Exec(ctx, "UPDATE secret_daily_jobs SET running_until = now() + interval '1 minute'"); err != nil {
		t.Fatal(err)
	}
	if ran(next, nil) {
		t.Error("run while another server may still run it")
	}
	if _, err := pool.Exec(ctx, "UPDATE secret_daily_jobs SET running_until = now() - interval '1 minute'"); err != nil {
		t.Fatal(err)
	}
	if !ran(next, nil) {
		t.Error("not taken over")
	}
}
