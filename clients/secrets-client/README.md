# @teppen/secrets-client

認証アプリの秘密の保管サービスから、秘密を取り出すためのライブラリ。システムユーザーとしてトークンを取り、秘密を取り出し、認証アプリが決めた時間（今は 5 分）だけ手元に持つ。

- Node.js 24 以上。ES モジュールだけ（Node.js 24 は CommonJS からも `require` できる）。
- サーバーで使う。アプリの秘密の鍵が要るので、ブラウザでは使わない。

## 準備

1. アプリの鍵を作る。秘密の鍵は `app-key.pem` にでき、公開鍵が画面に出る。

   アプリの置き場で、次を実行する。

```bash
node -e '
const { generateKeyPairSync } = require("node:crypto");
const { privateKey, publicKey } = generateKeyPairSync("ec", { namedCurve: "P-256" });
const pem = privateKey.export({ type: "pkcs8", format: "pem" });
require("node:fs").writeFileSync("app-key.pem", pem, { mode: 0o600, flag: "wx" });
console.log(JSON.stringify(publicKey.export({ format: "jwk" })));
'
```

2. アプリの持ち主が、認証アプリのアプリの画面で承認を申し込み、管理者に承認してもらう。公開鍵は、次のように渡す。
   - 「アプリの URL」のないアプリ（バッチなど）：申し込みの画面に貼る。
   - 「アプリの URL」のあるアプリ：`<アプリの URL>/auth-setup/jwks.json` で、`{"keys": [公開鍵]}` を返す。サインインは求めない。
3. 持ち主が、「秘密の保管」の API のスコープ `secrets:read` を「システムユーザー」として申し込み、システムユーザーを作って割り当てる。
4. 秘密を持つグループ（または、秘密を共有されたグループ）に、システムユーザーを入れる。

`app-key.pem` は秘密なので、リポジトリに入れない。鍵を入れ替えるときは、1 と 2 をもう一度行い、承認されたら新しい鍵でアプリを起動し直す（承認されたときから、古い鍵ではトークンを取れない）。

## 使い方

```bash
npm install @teppen/secrets-client
```

```ts
import { readFileSync } from "node:fs";
import { SecretsClient } from "@teppen/secrets-client";

// アプリで 1 つだけ作り、使い回す
const secrets = new SecretsClient({
  issuerUrl: "https://auth.example.com", // 認証アプリの公開 URL（ISSUER_URL）
  appId: "app-3Fq9LmT2",
  systemUserId: "sysuser-7Kq2mXw9",
  privateKey: readFileSync("/data/auth/app-key.pem", "utf8"),
});

// 種類と属性で選ぶ。送った属性がすべて同じ、ただ 1 つの項目を取り出す
const db = await secrets.takeOut({ kind: "db:postgres", attributes: { host: "db1", database: "pay" } });
db.attributes.username;
db.secrets.password;

// 項目の ID でも選べる
await secrets.takeOut("secret-4bBEvWvk");
```

取り出したものは変数などに持ち続けず、使うたびに `takeOut` を呼ぶ。手元にある間は、認証アプリを呼ばない。

### 秘密が入れ替わったとき

秘密が入れ替わると、手元の古い秘密では、接続先（DB など）で認証に失敗する。`use` は、このときに取り直して、もう一度だけ試す。

```ts
const client = await secrets.use(
  { kind: "db:postgres", attributes: { host: "db1", database: "pay" } },
  async ({ attributes, secrets }) => {
    const client = new pg.Client({ host: attributes.host, user: attributes.username, password: secrets.password });
    await client.connect();
    return client;
  },
  // 秘密を断られたエラーなら true。node-postgres では、パスワードの誤りは 28P01
  (error) => error instanceof pg.DatabaseError && error.code === "28P01",
);
```

取り直しても同じ秘密だったときは、もう一度は試さない（同じ誤りを重ねて、接続先で止められるのを防ぐ）。

## エラー

どれも `SecretsClientError` の一種。秘密の値・トークン・鍵は含まない。

| エラー | いつ | 見るところ |
| --- | --- | --- |
| `TokenRefusedError` | トークンを取れなかった。アプリが承認されていない、システムユーザーが止まっている、スコープがないなど | `error`（`invalid_grant` など） |
| `TakeOutRefusedError` | 取り出しを断られた。使えない項目、停止中、条件に合う項目がない・2 つ以上あるなど | `code`（`USE015` など）、`requestId` |
| `AuthAppUnavailableError` | 認証アプリにつながらない、認証アプリのエラー。あとで試すと直ることがある | `cause` |

`takeOut` の結果は、`console.log` や `JSON.stringify` に渡しても、秘密の値が出ない。`secrets` を取り出して渡すと出るので、ログに書かない。

## 通信

認証アプリとは https でつなぐ。社内の認証局の証明書を使っているなら、環境変数 `NODE_EXTRA_CA_CERTS` で渡す。プロキシを通すときなどは、`fetch` を差し替えられる（`new SecretsClient({ …, fetch })`）。

## 対応する認証アプリの版

| このライブラリ | 認証アプリ |
| --- | --- |
| 0.1 | 1.4.0 の次の版から。`SECRETS_ENABLED=true` のとき |
