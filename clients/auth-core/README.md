# teppen-auth-core

認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)）でサインインする Python のライブラリの、フレームワークによらない部分。

アプリが直接入れるものではない。フレームワークに合わせて、次を入れる。

| フレームワーク | ライブラリ |
| --- | --- |
| FastAPI | [`teppen-fastauth`](https://github.com/IT-TEPPEN/auth/tree/main/clients/fastauth) |
| Flask・Dash | [`teppen-flask-auth`](https://github.com/IT-TEPPEN/auth/tree/main/clients/flask-auth) |

動きは [`clients/contract`](https://github.com/IT-TEPPEN/auth/tree/main/clients/contract) の決まりのとおり。

## サインイン状態の置き場

アプリが用意し、`SessionStore` としてライブラリに渡す。アプリのすべてのプロセスから同じ場所を使う。中身は秘密。

```sql
CREATE TABLE app_sessions (key text PRIMARY KEY, value text NOT NULL, expires_at timestamptz NOT NULL);
```

```py
# app/sessions.py（SQLAlchemy の例）
from teppen_auth_core import SessionStore
from sqlalchemy import text
from app.db import engine

def read(key):
    with engine.connect() as c:
        return c.execute(text("SELECT value FROM app_sessions WHERE key = :key"), {"key": key}).scalar()

def add(key, value, expires_at):
    with engine.begin() as c:
        c.execute(text("DELETE FROM app_sessions WHERE expires_at < CURRENT_TIMESTAMP"))
        c.execute(
            text("INSERT INTO app_sessions (key, value, expires_at) VALUES (:key, :value, :expires_at)"),
            {"key": key, "value": value, "expires_at": expires_at},
        )

def replace(key, old, new):
    with engine.begin() as c:
        return c.execute(
            text("UPDATE app_sessions SET value = :new WHERE key = :key AND value = :old"),
            {"key": key, "old": old, "new": new},
        ).rowcount == 1

def delete(key):
    with engine.begin() as c:
        c.execute(text("DELETE FROM app_sessions WHERE key = :key"), {"key": key})

session_store = SessionStore(read=read, add=add, replace=replace, delete=delete)
```

`replace` は、値が `old` のままのときだけ書き換え、書き換えたかを返す。**読んでから書く 2 つの文に分けない。** 同じリフレッシュトークンを 2 回使うと、認証アプリは盗まれたとみなし、その人のサインインをすべてのアプリで止めるため。

## 開発（メンテナー向け）

```bash
cd clients/auth-core
pip install -e . -r requirements-test.txt
pytest
```

PostgreSQL の鍵の置き場のテストは、環境変数 `TEST_POSTGRES_URL`（空の DB の URL）があるときだけ動く。表 `app_keys` を作り直すので、アプリの DB を向けない。

フレームワークを通したテストは、`clients/contract` にある。
