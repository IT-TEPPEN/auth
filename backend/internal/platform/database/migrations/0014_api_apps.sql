-- rollback-to: 0009_standard_signing_keys
-- ADR-026 §1・§6: an API is a facet of an app; its identifier is issued. The auth app's own API
-- belongs to no app. The APIs that administrators registered with an identifier of their own
-- (0010, never released) have no app and are removed.
DELETE FROM api_scopes WHERE api_id <> 'api-selfauth';
DELETE FROM apis WHERE id <> 'api-selfauth';
ALTER TABLE apis ADD COLUMN app_id text UNIQUE REFERENCES apps (id);
