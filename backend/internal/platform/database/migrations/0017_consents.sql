-- rollback-to: 0009_standard_signing_keys
-- ADR-026 §5: what a person allowed an app on the consent screen.
CREATE TABLE consents (
    app_id     text        NOT NULL REFERENCES apps (id) ON DELETE CASCADE,
    user_id    bigint      NOT NULL,
    scopes     text[]      NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (app_id, user_id)
);
