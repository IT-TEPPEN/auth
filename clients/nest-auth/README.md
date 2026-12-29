# @teppen/nest-auth

Nest.js のアプリに、認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)）のシングルサインオンでサインインする。認証アプリの `OIDC_ENABLED=true` のときに使える。

- Node.js 24 以上、Nest.js 11・12（Express で動くもの。Fastify では使えない）。npm には、まだ公開していない。

## 使い方

1. 入れる。

   ```bash
   npm install @teppen/nest-auth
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
   import { SignInModule } from "@teppen/nest-auth";
   import { sessionStore } from "./sessions.js";

   @Module({
     imports: [SignInModule.forRoot(sessionStore)], // /auth/sign-in などと、SignInGuard が使うもの
     controllers: [OrdersController],
   })
   export class AppModule {}
   ```

   ```ts
   import { type SignedInUser, SignInGuard, User } from "@teppen/nest-auth";

   @Controller("orders")
   @UseGuards(SignInGuard)
   export class OrdersController {
     @Get()
     list(@User() user: SignedInUser) {
       return `${user.name} さん`;
     }
   }
   ```

- アプリ全体で求めるときは、`providers` に `{ provide: APP_GUARD, useClass: SignInGuard }` を足す。
- 置き場を、アプリのデータベースなどのプロバイダーから作るときは、`forRootAsync` を使う。

  ```ts
  SignInModule.forRootAsync({
    imports: [DatabaseModule],
    inject: [Database],
    useFactory: (db: Database) => createSessionStore(db),
  });
  ```

- `/auth/sign-in` などの入口は、`setGlobalPrefix` を付けていても、いつもアプリの URL のすぐ下に置く。

サインアウトは、`/auth/sign-out` に POST するフォームを置く。認証アプリからもサインアウトして、アプリのトップに戻る。スクリプトから呼ぶと `{"next_url": …}` を返すので、画面をその URL に移す。

```html
<form method="post" action="/auth/sign-out"><button>サインアウト</button></form>
```

## サインインした人の代わりに、ほかのアプリの API を呼ぶ

1. 持ち主が、認証アプリのアプリの画面で、呼ぶ API のスコープを「人の代わり」で申し込む。許すかは、その API の持ち主が決める。
2. 呼ぶ API の識別子と、そこで使うスコープを書き、`SignInModule` に渡す（`forRootAsync` では `otherApis`）。

   ```ts
   export const STOCK = { identifier: "https://auth.example.com/apis/api-3Fq9LmT2", scopes: ["items:read"] };

   SignInModule.forRoot(sessionStore, [STOCK]);
   ```

3. トークンを受け取って呼ぶ。

   ```ts
   import { ApiToken, RequireApiToken } from "@teppen/nest-auth";

   @Get("stock")
   @RequireApiToken(STOCK)
   async stock(@ApiToken(STOCK) token: string) {
     const headers = { Authorization: `Bearer ${token}` };
     return (await fetch("https://stock.example.com/api/items", { headers })).json();
   }
   ```

- サインインのときに、書いた API すべての同意をまとめて求める。API かスコープを書き足すと、サインイン済みの人も、次の操作でサインインに移る（認証アプリにサインイン済みなら、必要なときに同意画面だけが出る）。
- トークンは 5 分まで使い回し、ライブラリが取り直す。アプリで保管しない。ブラウザにも渡さない。
- サインインしていないときの扱いは、ほかの画面や API と同じ。使うことを許されていない API では 403、認証アプリにつながらないときは 503 を返す。
- サインインしたあとに API の持ち主が許したときは、その人がサインインし直すと使えるようになる。
- 許されたスコープだけが渡る。足りないと、呼んだ API が 403 を返す。
- トークンは、送った相手がそのまま使える。識別子と違うアプリの URL に送らない。
- `@RequireApiToken` は、サインインも確かめる。`SignInGuard` と両方を付けなくてよい。

## ほかのアプリに API を提供する

認証アプリに登録したほかのアプリが、認証アプリのトークンで呼ぶ API を作る。サインインの設定をしていないアプリでも使える。

1. 持ち主が、認証アプリの画面で API とスコープを登録する。
2. 環境変数 `AUTH_ISSUER_URL`（認証アプリの公開 URL）と `AUTH_API_IDENTIFIER`（登録した API の識別子）を設定する。
3. 必要なスコープを書く。

   ```ts
   import { ApiCaller, type Caller, RequireScopes } from "@teppen/nest-auth";

   @Controller("api/orders")
   export class OrdersApiController {
     @Get()
     @RequireScopes("orders:read")
     list(@ApiCaller() caller: Caller) {
       ...
     }
   }
   ```

- `@RequireScopes` は、コントローラーにも付けられる。メソッドにも付けると、両方のスコープが要る。
- `caller` の項目は `client_id`（呼んできたアプリの ID）・`user_id`（人の代わりに呼んだとき）・`system_user_id`（システムユーザーとして呼んだとき）・`scopes`・`jti`。
- どのデータを見せてよいかは、このライブラリは確かめない。`caller` を見て、アプリが決める。
- `SignInGuard` でアプリ全体にサインインを求めていても、`@RequireScopes` を付けた API は、トークンだけで確かめる。

## 動き

- サインインしていない人が画面を開くと、サインインに移り、終わると同じ画面に戻る。スクリプトからの呼び出しには 401 を返す。
- 入口、答えのステータス、5 分ごとの確認は、[すべてのライブラリに共通の決まり](https://github.com/IT-TEPPEN/auth/tree/main/clients/contract) のとおり。
- 断るときは `HttpException` を投げるので、答えの形は、アプリの例外フィルターで変えられる。
- `SignedInUser` の項目は `id`・`email`・`name`・`last_name`・`first_name`・`employee_num`・`phs_number`・`organizations`（`id`・`name`・`full_name` の一覧）。`id` のほかは `null` がありうる。`organizations` は、持ち主が認証アプリの画面で `own-organization:read` を「人の代わり」として申し込むまで `null`。
- 同じホスト名でポートだけが違うアプリとは、Cookie が共有される。アプリごとにホスト名を分ける。
