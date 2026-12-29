-- rollback-to: 0009_standard_signing_keys
-- ADR-010 §2.1: the scopes of other apps' APIs an app gets with a sign-in, as {"<API ID>": "<scopes>"}.
-- scopes keeps the auth app's own, which the version before this one reads.
ALTER TABLE authorization_requests ADD COLUMN api_scopes jsonb NOT NULL DEFAULT '{}';
ALTER TABLE refresh_tokens ADD COLUMN api_scopes jsonb NOT NULL DEFAULT '{}';
