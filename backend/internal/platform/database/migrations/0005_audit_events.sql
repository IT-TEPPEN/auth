-- rollback-to: 0004_email_case_insensitive
-- Audit log (ADR-012). Owned by the audit context; other contexts write through it.
-- Actors and targets are kept as text with no foreign keys: rows must outlive the users,
-- sessions and other things they name, and some IDs are not numbers.
CREATE TABLE audit_events (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    occurred_at timestamptz NOT NULL,
    -- user, system_user, anonymous or system
    actor_type  text        NOT NULL,
    actor_id    text,
    -- "<resource>:<verb>", e.g. auth:sign_in, users:lock
    action      text        NOT NULL,
    target_type text,
    target_id   text,
    result      text        NOT NULL,
    -- a fixed code for a failure or a denial, e.g. incorrect_password
    reason      text,
    ip          text,
    user_agent  text,
    request_id  text,
    trace_id    text,
    -- fields chosen per action, e.g. {"before": {...}, "after": {...}}; never a secret
    details     jsonb       NOT NULL DEFAULT '{}',
    CONSTRAINT audit_events_result_check CHECK (result IN ('success', 'failure', 'denied'))
);
CREATE INDEX audit_events_occurred_at_idx ON audit_events (occurred_at);

-- Rows are only appended. This guards against bugs in the application; the database owner can
-- still drop the triggers, which is why the same events are also copied to the application log.
CREATE FUNCTION audit_events_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION '監査ログ（audit_events）は追記だけです（%はできません）', TG_OP;
END $$;

CREATE TRIGGER audit_events_no_update_or_delete
    BEFORE UPDATE OR DELETE ON audit_events
    FOR EACH ROW EXECUTE FUNCTION audit_events_append_only();

CREATE TRIGGER audit_events_no_truncate
    BEFORE TRUNCATE ON audit_events
    FOR EACH STATEMENT EXECUTE FUNCTION audit_events_append_only();
