-- rollback-to: 0009_standard_signing_keys
-- ADR-026 §1: apps and their owners. The facets (SSO, server authentication, API) refer to apps.
CREATE TABLE apps (
    id          text PRIMARY KEY,
    name        text        NOT NULL,
    description text        NOT NULL,
    version     bigint      NOT NULL CHECK (version >= 1),
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL
);

CREATE TABLE app_owners (
    app_id     text   NOT NULL REFERENCES apps (id),
    account_id bigint NOT NULL,
    PRIMARY KEY (app_id, account_id)
);

CREATE INDEX app_owners_account ON app_owners (account_id);

-- ADR-025, ADR-026 §6: the APIs that receive tokens, a facet of an app (one at most). The auth
-- app's own API belongs to no app. The identifier is built from ISSUER_URL and the ID, not stored.
CREATE TABLE apis (
    id          text PRIMARY KEY,
    app_id      text UNIQUE REFERENCES apps (id),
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
