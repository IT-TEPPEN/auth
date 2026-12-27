-- rollback-to: 0009_standard_signing_keys
-- ADR-010 §1.1: the client_secrets of a confidential app's SSO settings. Only the SHA-256 hex of a
-- value is kept. Every client_secret expires (at most two years after it is issued).
CREATE TABLE app_sso_client_secrets (
    id         text PRIMARY KEY,
    app_id     text        NOT NULL REFERENCES app_sso_settings (app_id),
    name       text        NOT NULL,
    hash       text        NOT NULL,
    active     boolean     NOT NULL,
    created_by bigint      NOT NULL,
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL
);

CREATE INDEX app_sso_client_secrets_app ON app_sso_client_secrets (app_id);
