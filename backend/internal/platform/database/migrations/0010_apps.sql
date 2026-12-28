-- rollback-to: 0009_standard_signing_keys
-- ADR-026 §1: apps and their owners. The facets (SSO, the app approval, API) refer to apps.
CREATE TABLE apps (
    id          text PRIMARY KEY,
    name        text        NOT NULL,
    description text        NOT NULL,
    url         text        NOT NULL, -- empty for an app without one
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

-- ADR-026 §8: an administrator's approval of an app, with the key the app proves itself with (a JWK
-- with its public members only).
CREATE TABLE app_approvals (
    app_id         text PRIMARY KEY REFERENCES apps (id),
    public_key     text        NOT NULL,
    key_thumbprint text        NOT NULL,
    app_url        text        NOT NULL, -- where the key was taken from; empty if an owner pasted it
    repository_url text        NOT NULL,
    approved_by    bigint      NOT NULL,
    approved_at    timestamptz NOT NULL
);

-- ADR-026 §8: the last request of an app's owner for the approval, until it is approved.
CREATE TABLE app_approval_requests (
    app_id         text PRIMARY KEY REFERENCES apps (id),
    id             text        NOT NULL UNIQUE,
    public_key     text        NOT NULL,
    key_thumbprint text        NOT NULL,
    app_url        text        NOT NULL, -- as in app_approvals
    repository_url text        NOT NULL,
    requested_by   bigint      NOT NULL,
    requested_at   timestamptz NOT NULL,
    expires_at     timestamptz NOT NULL,
    rejected_by    bigint,
    rejected_at    timestamptz,
    CHECK ((rejected_by IS NULL) = (rejected_at IS NULL))
);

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
    -- ADR-026 §4: how an app gets the scope
    grant_policy text   NOT NULL CHECK (grant_policy IN ('after_approval', 'on_request', 'on_request_by_approved_app')),
    position    integer NOT NULL,
    PRIMARY KEY (api_id, name)
);

-- ADR-026 §4: an app may use a scope of another app's API, in one mode. A revoked grant is removed.
-- The foreign key keeps a scope while it has grants or requests.
CREATE TABLE grants (
    id           text PRIMARY KEY,
    app_id       text        NOT NULL REFERENCES apps (id),
    api_id       text        NOT NULL,
    scope        text        NOT NULL,
    mode         text        NOT NULL CHECK (mode IN ('delegated', 'system_user')),
    status       text        NOT NULL CHECK (status IN ('requested', 'approved', 'rejected')),
    requested_by bigint      NOT NULL,
    requested_at timestamptz NOT NULL,
    decided_by   bigint,
    decided_at   timestamptz,
    -- the grant policy that approved the grant without anyone; NULL otherwise
    approved_by_policy text CHECK (approved_by_policy IN ('on_request', 'on_request_by_approved_app')),
    UNIQUE (app_id, api_id, scope, mode),
    FOREIGN KEY (api_id, scope) REFERENCES api_scopes (api_id, name)
);

CREATE INDEX grants_api ON grants (api_id);

-- ADR-026 §8: the system users of approved apps. They replace system_users and its tables, which
-- the previous release still uses; app_id refers to an app of the client context, which the
-- systemuser context does not read.
CREATE TABLE app_system_users (
    id         text PRIMARY KEY,
    app_id     text        NOT NULL,
    name       text        NOT NULL,
    owner_id   bigint      NOT NULL,
    is_active  boolean     NOT NULL,
    version    bigint      NOT NULL CHECK (version >= 1),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    deleted_at timestamptz
);

CREATE UNIQUE INDEX app_system_users_name ON app_system_users (app_id, name) WHERE deleted_at IS NULL;

-- ADR-013: the accounts that may change a system user.
CREATE TABLE app_system_user_managers (
    system_user_id text   NOT NULL REFERENCES app_system_users (id),
    account_id     bigint NOT NULL,
    PRIMARY KEY (system_user_id, account_id)
);

CREATE INDEX app_system_user_managers_account ON app_system_user_managers (account_id);

-- ADR-026 §8: the scopes given to a system user. api_id and scope refer to a scope of an API of the
-- client context; a scope stays when the app may no longer use it, and then does not work.
CREATE TABLE app_system_user_scopes (
    system_user_id text NOT NULL REFERENCES app_system_users (id),
    api_id         text NOT NULL,
    scope          text NOT NULL,
    PRIMARY KEY (system_user_id, api_id, scope)
);
