# @teppen/auth-core

認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)）でサインインする Node.js のライブラリの、フレームワークによらない部分。Python の [`teppen-auth-core`](https://github.com/IT-TEPPEN/auth/tree/main/clients/auth-core) と同じ役割。

アプリが直接入れるものではない。フレームワークに合わせて、次を入れる。

| フレームワーク | ライブラリ |
| --- | --- |
| Hono | [`@teppen/hono-auth`](https://github.com/IT-TEPPEN/auth/tree/main/clients/hono-auth) |
| Express | [`@teppen/express-auth`](https://github.com/IT-TEPPEN/auth/tree/main/clients/express-auth) |
| Nest.js | [`@teppen/nest-auth`](https://github.com/IT-TEPPEN/auth/tree/main/clients/nest-auth) |

動きは [`clients/contract`](https://github.com/IT-TEPPEN/auth/tree/main/clients/contract) の決まりのとおり。

## サインイン状態の置き場

アプリが用意し、`SessionStore` としてライブラリに渡す。アプリのすべてのプロセスから同じ場所を使う。中身は秘密。

```sql
CREATE TABLE app_sessions (key text PRIMARY KEY, value text NOT NULL, expires_at timestamptz NOT NULL);
```

```ts
// sessions.ts（PostgreSQL の pg の例）
import type { SessionStore } from "@teppen/hono-auth"; // または @teppen/express-auth、@teppen/nest-auth
import { pool } from "./db.js";

export const sessionStore: SessionStore = {
  async read(key) {
    const { rows } = await pool.query("SELECT value FROM app_sessions WHERE key = $1", [key]);
    return rows[0]?.value;
  },
  async add(key, value, expiresAt) {
    await pool.query("DELETE FROM app_sessions WHERE expires_at < CURRENT_TIMESTAMP");
    await pool.query("INSERT INTO app_sessions (key, value, expires_at) VALUES ($1, $2, $3)", [key, value, expiresAt]);
  },
  async replace(key, oldValue, newValue) {
    const update = "UPDATE app_sessions SET value = $3 WHERE key = $1 AND value = $2";
    return (await pool.query(update, [key, oldValue, newValue])).rowCount === 1;
  },
  async delete(key) {
    await pool.query("DELETE FROM app_sessions WHERE key = $1", [key]);
  },
};
```

`replace` は、値が `oldValue` のままのときだけ書き換え、書き換えたかを返す。**読んでから書く 2 つの文に分けない。** 同じリフレッシュトークンを 2 回使うと、認証アプリは盗まれたとみなし、その人のサインインをすべてのアプリで止めるため。

## 開発（メンテナー向け）

```bash
cd clients
npm ci
npm run lint && npm run typecheck && npm test
```

PostgreSQL の鍵の置き場のテストは、環境変数 `TEST_POSTGRES_URL`（空の DB の URL）があるときだけ動く。表 `app_keys` を作り直すので、アプリの DB を向けない。

フレームワークを通したテストは、`clients/contract` にある。
