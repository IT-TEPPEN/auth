-- rollback-to: 0009_standard_signing_keys
-- ADR-015 §2: the temporary tokens that apps got to hand to others, by jti, and what each allows. The
-- token itself is not kept. Rows go after expires_at. (temporary_tokens is the table of 1.4.0.)
CREATE TABLE issued_temporary_tokens (
    id                    text PRIMARY KEY,
    app_id                text        NOT NULL,
    system_user_id        text        NOT NULL,
    api_identifier        text        NOT NULL,
    -- Only the API reads it, so it stays as written: json, not jsonb.
    authorization_details json        NOT NULL,
    issued_at             timestamptz NOT NULL,
    expires_at            timestamptz NOT NULL
);

CREATE INDEX issued_temporary_tokens_expires_at ON issued_temporary_tokens (expires_at);
