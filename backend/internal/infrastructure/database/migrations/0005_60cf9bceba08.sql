-- Alembic revision 60cf9bceba08（前: 678faaef0f9c）
-- 元: IT-TEPPEN/authentication auth-api/migrations/versions/60cf9bceba08_.py
-- alembic upgrade --sql の出力から、トランザクションと alembic_version の更新を除いたもの。
-- 既存のデータベースと同じスキーマにするため、適用済みのファイルは書き換えないこと。

CREATE TABLE jwk (
    kid VARCHAR(36) NOT NULL,
    n VARCHAR(1024) NOT NULL,
    e VARCHAR(256) NOT NULL,
    kty VARCHAR(10) NOT NULL,
    alg VARCHAR(10) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (kid)
);

CREATE TABLE jwk_secret (
    kid VARCHAR(36) NOT NULL,
    n VARCHAR(1024) NOT NULL,
    e VARCHAR(256) NOT NULL,
    kty VARCHAR(10) NOT NULL,
    alg VARCHAR(10) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (kid)
);

CREATE TABLE expired_jwk (
    kid VARCHAR(36) NOT NULL,
    expired_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (kid),
    FOREIGN KEY(kid) REFERENCES jwk (kid) ON DELETE CASCADE
);

CREATE TABLE expired_jwk_secret (
    kid VARCHAR(36) NOT NULL,
    expired_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (kid),
    FOREIGN KEY(kid) REFERENCES jwk_secret (kid) ON DELETE CASCADE
);

INSERT INTO jwk (kid, n, e, kty, alg, created_at)
            SELECT kid, n, e, kty, alg, now() FROM jwks;

DROP TABLE jwks;
