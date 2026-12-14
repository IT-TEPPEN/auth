-- rollback-to: 0009_standard_signing_keys
-- ADR-010 §1.3, ADR-025: the APIs that receive tokens. The identifier is the aud of their tokens.
CREATE TABLE apis (
    id          text PRIMARY KEY,
    identifier  text        NOT NULL UNIQUE,
    name        text        NOT NULL,
    description text        NOT NULL,
    version     bigint      NOT NULL CHECK (version >= 1),
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL
);

-- position keeps the order in which the scopes were registered. A3 refers to (api_id, name).
CREATE TABLE api_scopes (
    api_id      text    NOT NULL REFERENCES apis (id),
    name        text    NOT NULL,
    description text    NOT NULL,
    position    integer NOT NULL,
    PRIMARY KEY (api_id, name)
);
