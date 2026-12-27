-- rollback-to: 0009_standard_signing_keys
-- ADR-010 §2: an app's request to sign a person in, kept while they sign in, then the authorization
-- code issued for it. Only the code's SHA-256 hex is kept. Rows go some time after expires_at.
CREATE TABLE authorization_requests (
    id              text PRIMARY KEY,
    client_id       text        NOT NULL REFERENCES apps (id) ON DELETE CASCADE,
    redirect_uri    text        NOT NULL,
    scopes          text        NOT NULL,
    state           text        NOT NULL,
    nonce           text        NOT NULL,
    code_challenge  text        NOT NULL,
    signed_in_after timestamptz,
    interactive     boolean     NOT NULL,
    created_at      timestamptz NOT NULL,
    expires_at      timestamptz NOT NULL,
    -- The person refused the app on the consent screen (ADR-026 §5).
    refused_at      timestamptz,
    code_hash       text UNIQUE,
    sign_in_id      text REFERENCES sign_ins (id) ON DELETE CASCADE,
    user_id         bigint REFERENCES users (id) ON DELETE CASCADE,
    auth_time       timestamptz,
    -- How the person signed in: the ID token's amr.
    auth_method     text,
    code_issued_at  timestamptz,
    -- The code was traded for tokens; a second trade is refused (ADR-010 §2).
    code_used_at    timestamptz,
    -- The code's columns are set together.
    CHECK (num_nulls(code_hash, sign_in_id, user_id, auth_time, auth_method, code_issued_at) IN (0, 6)),
    CHECK (code_used_at IS NULL OR code_issued_at IS NOT NULL),
    CHECK (refused_at IS NULL OR code_hash IS NULL)
);

CREATE INDEX authorization_requests_expires_at ON authorization_requests (expires_at);
