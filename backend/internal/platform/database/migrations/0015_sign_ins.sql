-- rollback-to: 0009_standard_signing_keys
-- ADR-027 §1: one row per sign-in to this application. The browser's cookie holds a random value;
-- only its SHA-256 hex is kept. Authorization codes and refresh tokens of OIDC will refer to it.
CREATE TABLE sign_ins (
    id           text PRIMARY KEY,
    user_id      bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    key_hash     text        NOT NULL UNIQUE,
    method       text        NOT NULL CHECK (method IN ('pwd')),
    signed_in_at timestamptz NOT NULL,
    last_used_at timestamptz NOT NULL,
    ended        boolean     NOT NULL
);

CREATE INDEX sign_ins_user ON sign_ins (user_id);
