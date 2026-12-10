-- rollback-to: 0008_user_deletion
-- ADR-021: the signing keys of the standard-format tokens, shared by all servers. The legacy keys
-- stay in signing_keys. A key's state is not stored: it follows from the schedule and the time.
CREATE TABLE standard_signing_keys (
    kid           text PRIMARY KEY,
    purpose       text        NOT NULL CHECK (purpose IN ('standard_access_token')),
    alg           text        NOT NULL,
    -- PKIX (SubjectPublicKeyInfo) DER
    public_key    bytea       NOT NULL,
    published_at  timestamptz NOT NULL,
    signing_from  timestamptz NOT NULL,
    signing_until timestamptz NOT NULL,
    revoked_at    timestamptz,
    CHECK (published_at <= signing_from AND signing_from <= signing_until)
);
CREATE INDEX standard_signing_keys_purpose_idx ON standard_signing_keys (purpose);

-- The private halves, sealed with envelope encryption (platform/kms). A row is deleted once its key
-- no longer signs. The key pair is made before the key joins its ring, in the same transaction, so
-- the reference is checked at commit.
CREATE TABLE standard_signing_private_keys (
    kid            text PRIMARY KEY REFERENCES standard_signing_keys (kid) DEFERRABLE INITIALLY DEFERRED,
    -- PKCS #8 DER, sealed; the encryption context is the kid and the purpose
    ciphertext     bytea NOT NULL,
    encrypted_key  bytea NOT NULL
);
