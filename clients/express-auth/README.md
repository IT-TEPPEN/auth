# @teppen/express-auth

Express のアプリに、認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)）のシングルサインオンでサインインする。認証アプリの `OIDC_ENABLED=true` のときに使える。

- Node.js 24 以上、Express 4・5。npm には、まだ公開していない。

## 使い方

1. 入れる。

   ```bash
   npm install @teppen/express-auth
   ```

2. 持ち主が、認証アプリで SSO の設定を作り（`client_type` は `confidential`、サインインの戻り先は `<アプリの URL>/auth/callback`、サインアウトの戻り先は `<アプリの URL>/`。末尾の `/` も要る）、`client_secret` を発行する。
3. 環境変数を設定する。

   | 環境変数名 | 説明 | 例 |
   | --- | --- | --- |
   | AUTH_ISSUER_URL | 認証アプリの公開 URL | https://auth.example.com |
   | AUTH_APP_ID | 認証アプリでの、アプリの ID | app-3Fq9LmT2 |
   | AUTH_CLIENT_SECRET | 2 で発行した値。秘密なので、リポジトリに入れない | auth_cs_… |
   | AUTH_APP_URL | ブラウザから見た、このアプリの URL（末尾の `/` なし） | https://orders.example.com |

4. サインイン状態の置き場（`SessionStore`）を用意する。[書き方と例](https://github.com/IT-TEPPEN/auth/tree/main/clients/auth-core-node#サインイン状態の置き場)
5. アプリに組み込む。

   ```ts
   import { createSignIn, getSignedInUser } from "@teppen/express-auth";
   import express from "express";
   import { sessionStore } from "./sessions.js";

   const { routes, requireSignIn } = createSignIn(sessionStore);

   const app = express();
   app.use(routes); // /auth/sign-in など
   app.get("/orders", requireSignIn, (req, res) => {
     res.send(`${getSignedInUser(req).name} さん`);
   });
   ```

   アプリ全体で求めるときは、ほかの登録より前に `app.use(requireSignIn)` と書く。サインインの入口は、このときも通る。

サインアウトは、`/auth/sign-out` に POST するフォームを置く。認証アプリからもサインアウトして、アプリのトップに戻る。スクリプトから呼ぶと `{"next_url": …}` を返すので、画面をその URL に移す。

```html
<form method="post" action="/auth/sign-out"><button>サインアウト</button></form>
```

## サインインした人の代わりに、ほかのアプリの API を呼ぶ

1. 持ち主が、認証アプリのアプリの画面で、呼ぶ API のスコープを「人の代わり」で申し込む。許すかは、その API の持ち主が決める。
2. 呼ぶ API の識別子と、そこで使うスコープを書き、`createSignIn` に渡す。

   ```ts
   const stock = { identifier: "https://auth.example.com/apis/api-3Fq9LmT2", scopes: ["items:read"] };
   const { routes, requireSignIn, requireApiToken } = createSignIn(sessionStore, [stock]);
   ```

3. トークンを受け取って呼ぶ。

   ```ts
   import { getApiToken } from "@teppen/express-auth";

   app.get("/stock", requireApiToken(stock), async (req, res) => {
     const headers = { Authorization: `Bearer ${getApiToken(req, stock)}` };
     const answer = await fetch("https://stock.example.com/api/items", { headers });
     res.json(await answer.json());
   });
   ```

- サインインのときに、書いた API すべての同意をまとめて求める。API かスコープを書き足すと、サインイン済みの人も、次の操作でサインインに移る（認証アプリにサインイン済みなら、必要なときに同意画面だけが出る）。
- トークンは 5 分まで使い回し、ライブラリが取り直す。アプリで保管しない。ブラウザにも渡さない。
- サインインしていないときの扱いは、ほかの画面や API と同じ。使うことを許されていない API では 403、認証アプリにつながらないときは 503 を返す。
- サインインしたあとに API の持ち主が許したときは、その人がサインインし直すと使えるようになる。
- 許されたスコープだけが渡る。足りないと、呼んだ API が 403 を返す。
- トークンは、送った相手がそのまま使える。識別子と違うアプリの URL に送らない。
- `requireApiToken` は、サインインも確かめる。`requireSignIn` と両方を付けなくてよい。

## ほかのアプリに API を提供する

認証アプリに登録したほかのアプリが、認証アプリのトークンで呼ぶ API を作る。サインインの設定をしていないアプリでも使える。

1. 持ち主が、認証アプリの画面で API とスコープを登録する。
2. 環境変数 `AUTH_ISSUER_URL`（認証アプリの公開 URL）と `AUTH_API_IDENTIFIER`（登録した API の識別子）を設定する。
3. 必要なスコープを書く。

   ```ts
   import { getCaller, requireScopes } from "@teppen/express-auth";

   app.get("/api/orders", requireScopes("orders:read"), (req, res) => {
     const caller = getCaller(req);
     ...
   });
   ```

- `caller` の項目は `client_id`（呼んできたアプリの ID）・`user_id`（人の代わりに呼んだとき）・`system_user_id`（システムユーザーとして呼んだとき）・`scopes`・`jti`。
- どのデータを見せてよいかは、このライブラリは確かめない。`caller` を見て、アプリが決める。
- アプリ全体でサインインを求めるときは、API を `app.use(requireSignIn)` より前に登録する。後ろに登録すると、ほかのアプリは 401 になる。

## 動き

- サインインしていない人が画面を開くと、サインインに移り、終わると同じ画面に戻る。スクリプトからの呼び出しには 401 を返す。
- 入口、答えのステータス、5 分ごとの確認は、[すべてのライブラリに共通の決まり](https://github.com/IT-TEPPEN/auth/tree/main/clients/contract) のとおり。
- `getSignedInUser(req)` が返す `SignedInUser` の項目は `id`・`email`・`name`・`last_name`・`first_name`・`employee_num`・`phs_number`・`organizations`（`id`・`name`・`full_name` の一覧）。`id` のほかは `null` がありうる。`organizations` は、持ち主が認証アプリの画面で `own-organization:read` を「人の代わり」として申し込むまで `null`。
- 同じホスト名でポートだけが違うアプリとは、Cookie が共有される。アプリごとにホスト名を分ける。
