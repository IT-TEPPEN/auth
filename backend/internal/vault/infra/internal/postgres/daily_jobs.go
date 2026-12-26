package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/vault/app"
)

// PostgresDailyJobs keeps in secret_daily_jobs the last day each job ran on. The advisory lock
// makes the other servers wait, and then find that the job has run.
type PostgresDailyJobs struct{ db *database.DB }

var _ app.DailyJobPort = (*PostgresDailyJobs)(nil)

func NewPostgresDailyJobs(db *database.DB) *PostgresDailyJobs { return &PostgresDailyJobs{db: db} }

func (j *PostgresDailyJobs) RunOnce(ctx context.Context, job string, now time.Time, run func(ctx context.Context) error) (err error) {
	defer derrors.Wrap(&err, "vault.PostgresDailyJobs.RunOnce")
	today := now.UTC().Format(time.DateOnly)
	return j.db.WithinTx(ctx, func(ctx context.Context) error {
		if err := j.db.Lock(ctx, "secret-daily-jobs:"+job); err != nil {
			return err
		}
		var ran bool
		err := j.db.Q(ctx).QueryRow(ctx, "SELECT last_run_on >= $2::date FROM secret_daily_jobs WHERE job = $1", job, today).Scan(&ran)
		if err != nil && err != pgx.ErrNoRows {
			return err
		}
		if ran {
			return nil
		}
		if err := run(ctx); err != nil {
			return err
		}
		_, err = j.db.Q(ctx).Exec(ctx, `INSERT INTO secret_daily_jobs (job, last_run_on) VALUES ($1, $2::date)
			ON CONFLICT (job) DO UPDATE SET last_run_on = EXCLUDED.last_run_on`, job, today)
		return err
	})
}
