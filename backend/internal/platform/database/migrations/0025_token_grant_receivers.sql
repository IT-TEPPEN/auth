-- rollback-to: 0009_standard_signing_keys
-- ADR-010 §1.3: an administrator approves an API as a receiver of token grants (ADR-015), for the
-- types of operations (RFC 9396) that grants for it may name.
ALTER TABLE apis
    ADD COLUMN token_grant_types       text[],
    ADD COLUMN token_grant_approved_by bigint,
    ADD COLUMN token_grant_approved_at timestamptz,
    ADD CONSTRAINT apis_token_grants CHECK (
        (token_grant_types IS NULL) = (token_grant_approved_by IS NULL)
        AND (token_grant_types IS NULL) = (token_grant_approved_at IS NULL)
    );
