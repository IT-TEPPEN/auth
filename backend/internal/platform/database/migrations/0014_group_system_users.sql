-- rollback-to: 0009_standard_signing_keys
-- ADR-022 §4: the system users in a group. system_user_id refers to a system user of the
-- systemuser context, which the group context does not read; UNIQUE keeps it in one group at most.
CREATE TABLE group_system_users (
    group_id       text NOT NULL REFERENCES groups (id),
    system_user_id text NOT NULL UNIQUE,
    PRIMARY KEY (group_id, system_user_id)
);
