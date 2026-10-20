-- Alembic revision 66903eddbbb9（前: 60cf9bceba08）
-- 元: IT-TEPPEN/authentication auth-api/migrations/versions/66903eddbbb9_add_v2_token_models.py
-- alembic upgrade --sql の出力から、トランザクションと alembic_version の更新を除いたもの。
-- 既存のデータベースと同じスキーマにするため、適用済みのファイルは書き換えないこと。

CREATE TABLE system_users (
    id VARCHAR NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    is_deleted BOOLEAN NOT NULL,
    PRIMARY KEY (id)
);

CREATE TABLE temporary_tokens (
    token VARCHAR NOT NULL,
    user_id VARCHAR NOT NULL,
    token_for VARCHAR NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    expired_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (token)
);

CREATE INDEX ix_temporary_tokens_expired_at ON temporary_tokens (expired_at);

CREATE TABLE system_user_access_keys (
    id VARCHAR NOT NULL,
    name VARCHAR NOT NULL,
    system_user_id VARCHAR NOT NULL,
    hashed_access_key VARCHAR NOT NULL,
    is_active BOOLEAN NOT NULL,
    created_by INTEGER NOT NULL,
    optional_fields JSONB NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY(system_user_id) REFERENCES system_users (id) ON DELETE CASCADE
);

CREATE TABLE system_user_current_versions (
    id VARCHAR NOT NULL,
    version INTEGER NOT NULL,
    newest_version INTEGER NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY(id) REFERENCES system_users (id) ON DELETE CASCADE
);

CREATE INDEX ix_system_user_current_versions_id ON system_user_current_versions (id);

CREATE TABLE system_user_versions (
    id VARCHAR NOT NULL,
    version INTEGER NOT NULL,
    username VARCHAR NOT NULL,
    owner_id INTEGER NOT NULL,
    is_active BOOLEAN NOT NULL,
    optional_fields JSONB NOT NULL,
    PRIMARY KEY (id, version),
    FOREIGN KEY(id) REFERENCES system_users (id) ON DELETE CASCADE
);

CREATE INDEX ix_system_user_versions_id ON system_user_versions (id);

CREATE INDEX ix_system_user_versions_version ON system_user_versions (version);

CREATE TABLE expired_system_user_access_keys (
    id VARCHAR NOT NULL,
    expired_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY(id) REFERENCES system_user_access_keys (id) ON DELETE CASCADE
);

CREATE INDEX ix_expired_system_user_access_keys_id ON expired_system_user_access_keys (id);
