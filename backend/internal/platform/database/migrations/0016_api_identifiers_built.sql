-- rollback-to: 0009_standard_signing_keys
-- ADR-026 §6: an API's identifier is built from ISSUER_URL and its ID, not stored.
ALTER TABLE apis DROP COLUMN identifier;
