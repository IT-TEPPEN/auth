-- rollback-to: 0009_standard_signing_keys
-- ADR-016 §9: how often the auth app rotates the item's secret by itself (null: never), and when the
-- last rotation failed, until the secret is replaced.
ALTER TABLE secret_items ADD COLUMN rotation_interval_days integer CHECK (rotation_interval_days > 0);
ALTER TABLE secret_items ADD COLUMN rotation_failed_at timestamptz;

-- Until when the server that runs the job may take: another one runs it if that server stopped.
ALTER TABLE secret_daily_jobs ADD COLUMN running_until timestamptz;
