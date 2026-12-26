-- rollback-to: 0009_standard_signing_keys
-- ADR-010 §1.1, ADR-026 §1: an app's SSO settings, a facet of the app (one at most). The app's ID
-- is the client_id. The redirect URIs keep the order they were entered in.
CREATE TABLE app_sso_settings (
    app_id                    text PRIMARY KEY REFERENCES apps (id),
    client_type               text        NOT NULL CHECK (client_type IN ('confidential', 'public')),
    redirect_uris             text[]      NOT NULL,
    post_logout_redirect_uris text[]      NOT NULL,
    version                   bigint      NOT NULL CHECK (version >= 1),
    created_at                timestamptz NOT NULL,
    updated_at                timestamptz NOT NULL
);
