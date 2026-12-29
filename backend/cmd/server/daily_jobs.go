package main

import (
	"context"
	"log/slog"
	"time"
)

// dailyJobsInterval is how often every server asks whether today's jobs have run: they run within this
// long after midnight UTC.
const dailyJobsInterval = time.Hour

// dailyJob runs once a day on one server, however often it is asked (ADR-016 §9).
type dailyJob interface {
	Run(ctx context.Context) error
}

// runDailyJobs asks each job now and then every interval until ctx ends, in the background: a job may
// wait for another server that runs it. Failures are logged and the next time tries again.
func runDailyJobs(ctx context.Context, interval time.Duration, jobs ...dailyJob) {
	for _, job := range jobs {
		go func() {
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for {
				if err := job.Run(ctx); err != nil && ctx.Err() == nil {
					slog.ErrorContext(ctx, "1 日 1 回の処理に失敗しました", errAttr(err))
				}
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}
			}
		}()
	}
}
