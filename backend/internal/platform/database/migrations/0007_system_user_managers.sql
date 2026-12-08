-- rollback-to: 0004_email_case_insensitive
-- Managers of a system user: the users who may change it (ADR-013). owner_id stays as who created it.
CREATE TABLE system_user_managers (
    system_user_id text   NOT NULL REFERENCES system_users (id) ON DELETE CASCADE,
    account_id     bigint NOT NULL REFERENCES users (id),
    PRIMARY KEY (system_user_id, account_id)
);
CREATE INDEX system_user_managers_account_id_idx ON system_user_managers (account_id);

-- Every system user starts with its owner as the only manager.
INSERT INTO system_user_managers (system_user_id, account_id) SELECT id, owner_id FROM system_users;
-- The previous release does not know managers; this keeps system users it creates managed by their owner.
CREATE FUNCTION system_user_owner_is_manager() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO system_user_managers (system_user_id, account_id) VALUES (NEW.id, NEW.owner_id)
    ON CONFLICT DO NOTHING;
    RETURN NULL;
END
$$;
CREATE TRIGGER system_user_owner_is_manager AFTER INSERT ON system_users
    FOR EACH ROW EXECUTE FUNCTION system_user_owner_is_manager();
