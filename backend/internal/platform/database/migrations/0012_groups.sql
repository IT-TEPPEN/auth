-- rollback-to: 0009_standard_signing_keys
-- ADR-022: groups of people (and later system users) who use things together.
CREATE TABLE groups (
    id          text PRIMARY KEY,
    name        text        NOT NULL,
    description text        NOT NULL,
    version     bigint      NOT NULL CHECK (version >= 1),
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL,
    -- a deleted group keeps its row, so that its ID is not used again
    deleted_at  timestamptz
);

-- Who is in a group. member_type and member_id leave room for members other than accounts
-- (ADR-022 §6).
CREATE TABLE group_members (
    group_id    text    NOT NULL REFERENCES groups (id),
    member_type text    NOT NULL CHECK (member_type IN ('account')),
    member_id   text    NOT NULL,
    manager     boolean NOT NULL,
    PRIMARY KEY (group_id, member_type, member_id)
);

CREATE INDEX group_members_member ON group_members (member_type, member_id);
