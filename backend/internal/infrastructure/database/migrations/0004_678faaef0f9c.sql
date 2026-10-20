-- Alembic revision 678faaef0f9c（前: bf6a844389f0）
-- 元: IT-TEPPEN/authentication auth-api/migrations/versions/678faaef0f9c_.py
-- alembic upgrade --sql の出力から、トランザクションと alembic_version の更新を除いたもの。
-- 既存のデータベースと同じスキーマにするため、適用済みのファイルは書き換えないこと。

CREATE TABLE sign_in_trials (
    id SERIAL NOT NULL,
    email VARCHAR(255) NOT NULL,
    trial_at TIMESTAMP WITH TIME ZONE NOT NULL,
    is_success BOOLEAN NOT NULL,
    failure_reason VARCHAR(32) NOT NULL,
    from_ip VARCHAR(50) NOT NULL,
    user_agent VARCHAR(255) NOT NULL,
    PRIMARY KEY (id)
);

CREATE INDEX ix_sign_in_trials_email ON sign_in_trials (email);

CREATE INDEX ix_sign_in_trials_trial_at ON sign_in_trials (trial_at);

ALTER TABLE authentications ADD COLUMN last_locked_at TIMESTAMP WITH TIME ZONE;

ALTER TABLE authentications ADD COLUMN is_locked BOOLEAN DEFAULT 'false' NOT NULL;
