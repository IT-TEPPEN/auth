-- rollback-to: 0009_standard_signing_keys
-- ADR-015 §2: what the holder of a token may do at an API, for the system user the token was issued
-- to. The id is the token's jti; the token itself is not kept. Rows go after expires_at.
CREATE TABLE token_grants (
    id                    text PRIMARY KEY,
    app_id                text        NOT NULL,
    system_user_id        text        NOT NULL,
    api_identifier        text        NOT NULL,
    -- Only the API reads it, so it stays as written: json, not jsonb.
    authorization_details json        NOT NULL,
    issued_at             timestamptz NOT NULL,
    expires_at            timestamptz NOT NULL
);

CREATE INDEX token_grants_expires_at ON token_grants (expires_at);
