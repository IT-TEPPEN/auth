-- rollback-to: 0004_email_case_insensitive
-- ADR-013: an admin can delete an account for good. The row and the ID stay (other systems keep the
-- ID); the email and the employee number stay as a record but are unique only among accounts that
-- are not deleted, so that the same person can be created again with a new ID.
ALTER TABLE users ADD COLUMN deleted_at timestamptz;
-- A unique index cannot look at users, so profiles keep the deletion time too (written together).
ALTER TABLE user_profiles ADD COLUMN deleted_at timestamptz;

DROP INDEX users_email_lower_key;
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email)) WHERE deleted_at IS NULL;

ALTER TABLE user_profiles DROP CONSTRAINT user_profiles_employee_num_key;
CREATE UNIQUE INDEX user_profiles_employee_num_key ON user_profiles (employee_num) WHERE deleted_at IS NULL;
