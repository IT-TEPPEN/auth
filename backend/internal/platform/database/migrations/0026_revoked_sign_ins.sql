-- rollback-to: 0023_issued_access_tokens
-- ADR-027 §5: a revoked sign-in has ended, and even its offline refresh tokens work no more, unlike
-- those of one the person signed out of.
ALTER TABLE sign_ins ADD COLUMN revoked boolean NOT NULL DEFAULT false CHECK (ended OR NOT revoked);
