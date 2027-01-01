package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/vault/app"
)

// A job stops well before another server may take it over: it checks the time only between its steps.
const (
	dailyJobTimeout = 45 * time.Minute
	dailyJobLease   = time.Hour
)

// PostgresDailyJobs keeps in secret_daily_jobs the last day each job ran on and which are running. No
// connection is held while a job runs: it takes its own, and could wait forever for a second one.
type PostgresDailyJobs struct{ db *database.DB }

var _ app.DailyJobPort = (*PostgresDailyJobs)(nil)

func NewPostgresDailyJobs(db *database.DB) *PostgresDailyJobs { return &PostgresDailyJobs{db: db} }

func (j *PostgresDailyJobs) RunOnce(ctx context.Context, job string, now time.Time, run func(ctx context.Context) error) (err error) {
	defer derrors.Wrap(&err, "vault.PostgresDailyJobs.RunOnce")
	today := now.UTC().Format(time.DateOnly)
	claimed, err := j.db.Q(ctx).Exec(ctx, `
		INSERT INTO secret_daily_jobs AS j (job, last_run_on, running_until) VALUES ($1, '-infinity', now() + $3::interval)
		ON CONFLICT (job) DO UPDATE SET running_until = EXCLUDED.running_until
		WHERE j.last_run_on < $2::date AND (j.running_until IS NULL OR j.running_until < now())`, job, today, dailyJobLease)
	if err != nil || claimed.RowsAffected() == 0 {
		return err
	}
	running, cancel := context.WithTimeout(ctx, dailyJobTimeout)
	defer cancel()
	failure := run(running)
	// Also when the server is stopping, so that another one need not wait.
	_, err = j.db.Q(ctx).Exec(context.WithoutCancel(ctx), `
		UPDATE secret_daily_jobs SET running_until = NULL, last_run_on = CASE WHEN $3 THEN $2::date ELSE last_run_on END
		 WHERE job = $1`, job, today, failure == nil)
	return errors.Join(failure, err)
}
