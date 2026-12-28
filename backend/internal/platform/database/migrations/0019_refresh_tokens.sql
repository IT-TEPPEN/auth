-- rollback-to: 0009_standard_signing_keys
-- ADR-027 §7: the refresh tokens of OIDC, one row per grant. Each use replaces the token; only
-- SHA-256 hex is kept. Rows go when they can no longer be used: with their sign-in, or, for
-- offline_access, 90 days after their last use (ADR-027 §6).
CREATE TABLE refresh_tokens (
    id                       text PRIMARY KEY,
    sign_in_id               text        NOT NULL REFERENCES sign_ins (id) ON DELETE CASCADE,
    client_id                text        NOT NULL REFERENCES apps (id) ON DELETE CASCADE,
    user_id                  bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- The request whose code was traded for the first token; null once the request is deleted.
    authorization_request_id text UNIQUE REFERENCES authorization_requests (id) ON DELETE SET NULL,
    scopes                   text        NOT NULL,
    -- offline_access: the token outlives the sign-in.
    offline                  boolean     NOT NULL,
    auth_time                timestamptz NOT NULL,
    auth_method              text        NOT NULL,
    current_hash             text        NOT NULL,
    -- The token the current one replaced, still taken for 30 seconds after rotated_at.
    previous_hash            text,
    rotated_at               timestamptz,
    created_at               timestamptz NOT NULL,
    stopped_at               timestamptz,
    CHECK ((previous_hash IS NULL) = (rotated_at IS NULL))
);

CREATE INDEX refresh_tokens_sign_in ON refresh_tokens (sign_in_id);

-- Every token a grant ever had, so that an old one is recognised when it comes back (ADR-027 §7).
CREATE TABLE refresh_token_hashes (
    hash             text PRIMARY KEY,
    refresh_token_id text NOT NULL REFERENCES refresh_tokens (id) ON DELETE CASCADE
);

CREATE INDEX refresh_token_hashes_refresh_token ON refresh_token_hashes (refresh_token_id);
