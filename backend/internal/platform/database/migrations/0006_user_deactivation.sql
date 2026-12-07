-- rollback-to: 0004_email_case_insensitive
-- ADR-013: an admin can deactivate an account and make it active again. NULL means active.
ALTER TABLE users ADD COLUMN deactivated_at timestamptz;
