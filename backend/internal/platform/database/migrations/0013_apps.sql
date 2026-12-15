-- rollback-to: 0009_standard_signing_keys
-- ADR-026 §1: apps and their owners. The facets (SSO, server authentication, API) refer to apps later.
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
