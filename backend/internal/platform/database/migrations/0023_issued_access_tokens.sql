-- rollback-to: 0009_standard_signing_keys
-- ADR-010 §2.1: the access tokens apps got for people, by jti, so that the token endpoint finds the
-- sign-in of one it trades for a token of another app's API. The token itself is not kept. Rows go
-- after expires_at.
CREATE TABLE issued_access_tokens (
    id               text PRIMARY KEY,
    refresh_token_id text        NOT NULL REFERENCES refresh_tokens (id) ON DELETE CASCADE,
    -- As in refresh_tokens; fewer when the app narrowed them at the refresh.
    api_scopes       jsonb       NOT NULL,
    expires_at       timestamptz NOT NULL
);

CREATE INDEX issued_access_tokens_refresh_token ON issued_access_tokens (refresh_token_id);
CREATE INDEX issued_access_tokens_expires_at ON issued_access_tokens (expires_at);
