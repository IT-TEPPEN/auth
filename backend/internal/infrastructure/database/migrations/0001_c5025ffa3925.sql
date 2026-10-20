-- Alembic revision c5025ffa3925（前: (なし)）
-- 元: IT-TEPPEN/authentication auth-api/migrations/versions/c5025ffa3925_.py
-- alembic upgrade --sql の出力から、トランザクションと alembic_version の更新を除いたもの。
-- 既存のデータベースと同じスキーマにするため、適用済みのファイルは書き換えないこと。

CREATE TABLE authentications (
    id SERIAL NOT NULL,
    email VARCHAR(50) NOT NULL,
    password VARCHAR(64) NOT NULL,
    validated BOOLEAN NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
    delete_flag BOOLEAN NOT NULL,
    PRIMARY KEY (id),
    UNIQUE (email)
);

CREATE TABLE jwks (
    id SERIAL NOT NULL,
    n VARCHAR(1024) NOT NULL,
    e VARCHAR(256) NOT NULL,
    kid VARCHAR(5) NOT NULL,
    kty VARCHAR(10) NOT NULL,
    alg VARCHAR(10) NOT NULL,
    PRIMARY KEY (id)
);

CREATE TABLE organizations (
    id SERIAL NOT NULL,
    name VARCHAR(50) NOT NULL,
    parent INTEGER,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
    delete_flag BOOLEAN NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY(parent) REFERENCES organizations (id)
);

CREATE TABLE reset_tokens (
    id SERIAL NOT NULL,
    user_id INTEGER NOT NULL,
    use_case VARCHAR(64) NOT NULL,
    value VARCHAR(64) NOT NULL,
    exp TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY(user_id) REFERENCES authentications (id) ON DELETE CASCADE
);

CREATE TABLE salts (
    user_id INTEGER NOT NULL,
    value VARCHAR(10) NOT NULL,
    PRIMARY KEY (user_id),
    FOREIGN KEY(user_id) REFERENCES authentications (id) ON DELETE CASCADE
);

CREATE TABLE users (
    id INTEGER NOT NULL,
    employee_num VARCHAR(11) NOT NULL,
    last_name VARCHAR(50) NOT NULL,
    first_name VARCHAR(50) NOT NULL,
    phs_number VARCHAR(10),
    is_admin BOOLEAN DEFAULT 'false' NOT NULL,
    belong_organization INTEGER,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY(belong_organization) REFERENCES organizations (id) ON DELETE SET NULL,
    FOREIGN KEY(id) REFERENCES authentications (id) ON DELETE CASCADE,
    UNIQUE (employee_num)
);

CREATE TABLE valid_refresh_tokens (
    id SERIAL NOT NULL,
    user_id INTEGER,
    key VARCHAR(32) NOT NULL,
    usecase VARCHAR(64) NOT NULL,
    token_exp TIMESTAMP WITH TIME ZONE,
    exp TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY(user_id) REFERENCES authentications (id) ON DELETE CASCADE
);

CREATE TABLE validate_email_codes (
    user_id INTEGER NOT NULL,
    code VARCHAR(6) NOT NULL,
    failed_count INTEGER,
    exp TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (user_id),
    FOREIGN KEY(user_id) REFERENCES authentications (id) ON DELETE CASCADE
);

CREATE TABLE organization_owners (
    id SERIAL NOT NULL,
    user_id INTEGER NOT NULL,
    "organization.id" INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY("organization.id") REFERENCES organizations (id) ON DELETE CASCADE,
    FOREIGN KEY(user_id) REFERENCES users (id) ON DELETE CASCADE
);
