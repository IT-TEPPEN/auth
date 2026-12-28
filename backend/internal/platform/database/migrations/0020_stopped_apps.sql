-- rollback-to: 0009_standard_signing_keys
-- ADR-026 §4: an administrator stops an app, and every token of it is refused until it is resumed.
ALTER TABLE apps
    ADD COLUMN stopped_by bigint,
    ADD COLUMN stopped_at timestamptz,
    ADD CONSTRAINT apps_stopped CHECK ((stopped_by IS NULL) = (stopped_at IS NULL));
