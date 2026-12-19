-- rollback-to: 0009_standard_signing_keys
-- ADR-016: the items of the secrets service. group_id refers to a group of the group context
-- (ADR-022), which the vault context does not read.
CREATE TABLE secret_items (
    id         text PRIMARY KEY,
    group_id   text        NOT NULL,
    kind       text        NOT NULL,
    name       text        NOT NULL,
    tags       text[]      NOT NULL,
    usage      text        NOT NULL CHECK (usage IN ('mediated', 'system', 'shown')),
    -- canonical JSON of the fields that are not secret
    attributes jsonb       NOT NULL,
    status     text        NOT NULL CHECK (status IN ('active', 'suspended')),
    -- the current version of the secret
    version    bigint      NOT NULL CHECK (version >= 1),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    UNIQUE (group_id, name)
);

-- Each version of a secret, sealed with envelope encryption (platform/kms) under its own data key.
-- The encryption context is the item, the version, the kind and the group: a sealed secret moved
-- to another row does not open.
CREATE TABLE secret_item_versions (
    item_id       text        NOT NULL REFERENCES secret_items (id),
    version       bigint      NOT NULL CHECK (version >= 1),
    expires_at    timestamptz,
    ciphertext    bytea       NOT NULL,
    encrypted_key bytea       NOT NULL,
    created_at    timestamptz NOT NULL,
    PRIMARY KEY (item_id, version)
);

-- ADR-016 §7: another group may use the item. group_id refers to a group of the group context. An
-- expired share stays until a manager removes it.
CREATE TABLE secret_item_shares (
    item_id    text        NOT NULL REFERENCES secret_items (id),
    group_id   text        NOT NULL,
    expires_at timestamptz,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (item_id, group_id)
);

CREATE INDEX secret_item_shares_group ON secret_item_shares (group_id);
