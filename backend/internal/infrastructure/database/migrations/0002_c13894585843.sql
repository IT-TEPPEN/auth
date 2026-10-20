-- Alembic revision c13894585843（前: c5025ffa3925）
-- 元: IT-TEPPEN/authentication auth-api/migrations/versions/c13894585843_.py
-- alembic upgrade --sql の出力から、トランザクションと alembic_version の更新を除いたもの。
-- 既存のデータベースと同じスキーマにするため、適用済みのファイルは書き換えないこと。

CREATE TABLE sites (
    id SERIAL NOT NULL,
    url VARCHAR(512) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
    delete_flag BOOLEAN NOT NULL,
    PRIMARY KEY (id)
);
