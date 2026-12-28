-- rollback-to: 0009_standard_signing_keys
-- ADR-026 §5: what a person allowed an app on the consent screen.
CREATE TABLE consents (
    app_id                  text        NOT NULL REFERENCES apps (id) ON DELETE CASCADE,
    user_id                 bigint      NOT NULL,
    -- Without offline_access, which is allowed for a year from offline_access_given_at (ADR-027 §6).
    scopes                  text[]      NOT NULL,
    offline_access_given_at timestamptz,
    updated_at              timestamptz NOT NULL,
    PRIMARY KEY (app_id, user_id)
);
