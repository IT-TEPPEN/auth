-- rollback-to: 0009_standard_signing_keys
-- ADR-016 §9: the last day (UTC) each daily job of the secrets service ran on, so that one server
-- runs it once a day.
CREATE TABLE secret_daily_jobs (
    job         text PRIMARY KEY,
    last_run_on date NOT NULL
);
