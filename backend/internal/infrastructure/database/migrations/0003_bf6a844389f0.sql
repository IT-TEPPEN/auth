-- Alembic revision bf6a844389f0（前: c13894585843）
-- 元: IT-TEPPEN/authentication auth-api/migrations/versions/bf6a844389f0_.py
-- alembic upgrade --sql の出力から、トランザクションと alembic_version の更新を除いたもの。
-- 既存のデータベースと同じスキーマにするため、適用済みのファイルは書き換えないこと。

ALTER TABLE valid_refresh_tokens ALTER COLUMN usecase TYPE VARCHAR(128);
