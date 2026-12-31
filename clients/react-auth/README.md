# React 認証ライブラリ

独自認証アプリケーションを利用し、認証機能を組み込むためのフロントエンド用の認証ライブラリ。  

アプリのサインインの方法で、読み込み元が変わる。

| 読み込み元 | サインインの方法 |
| --- | --- |
| `@teppen/react-auth/sso` | 認証アプリの SSO。トークンはアプリのサーバーが持つ。新しく作るアプリはこちら |
| `@teppen/react-auth` | 今までの方法。トークンをブラウザが持つ |

## SSO でサインインする（`@teppen/react-auth/sso`）

アプリのサーバーに、サインインを組み込む。言語とフレームワークは、[共通の決まり](https://github.com/IT-TEPPEN/auth/tree/main/clients/contract)に合うものならどれでもよい（[ライブラリの一覧](https://github.com/IT-TEPPEN/auth#ほかのアプリ向けのライブラリclients)）。画面の側には、環境変数もリフレッシュ用のページも要らない。

ブラウザから見て、画面と API が同じホストの直下にあること（`/auth/…` と画面が、同じ `https://orders.example.com` にある）。開発サーバーでは、`/auth` と API のパスを、アプリのサーバーに転送する。

```tsx
"use client";

import { AuthenticationProvider, axiosPrivate, redirectSignInPage, SwitchBySignedInStatus, useAuthentication, useSignOut } from "@teppen/react-auth/sso";

export function App() {
  return (
    <AuthenticationProvider>
      <SwitchBySignedInStatus
        signedIn={<Orders />}
        notSignedIn={<button onClick={() => redirectSignInPage()}>サインイン</button>}
      />
    </AuthenticationProvider>
  );
}

function Orders() {
  const { user } = useAuthentication();
  const { signOut } = useSignOut();
  // 401 で、サインインが切れていたら、サインインに移る
  const order = () => axiosPrivate.post("/api/orders");
  // ...
}
```

| 使うもの | すること |
| --- | --- |
| `useAuthentication()` | `signedIn`・`isLoading`・`user`（`TSignedInUser`）・`error`（サインインしているかを確かめられないとき。`user` は、最後に分かった人のまま）。`AuthenticationProvider` の中で使う |
| `SwitchBySignedInStatus`・`DisplayOnlySignedIn`・`DisplayOnlyNotSignedIn` | サインインしているかで、出すものを変える |
| `axiosPrivate` | API が 401 を返し、サインインも切れていたら、サインインに移る。API が別の理由で返した 401 では移らない。呼び出しは、どちらでも失敗になる |
| `redirectSignInPage(backUrl?)` | サインインに移る。終わると、今のページか `backUrl` に戻る |
| `useSignOut()` の `signOut()` | アプリと認証アプリからサインアウトし、アプリのトップに移る。失敗したら例外 |

サインインに移りたくない呼び出しには、ふつうの `axios` や `fetch` を使う。Cookie は自動で付く。

### 今までの方法から移る

1. 読み込み元を `@teppen/react-auth/sso` に変える。
2. `useAuthentication()` の `payload` を `user` に変える。`is_admin` はない（認証アプリの管理者かどうかは、ほかのアプリに渡さない）。組織は `organizations`（一覧）になる。
3. `useSWRGetUserInfo` は `useAuthentication` に、`axiosPublic` と `axiosPrivateNoRedirect` は `axios` に変える。
4. リフレッシュ用のページと、環境変数を消す。

## 今までの方法（`@teppen/react-auth`）

## ライブラリのセットアップ方法

### 1. ライブラリのインストール (初回のみ)

```bash
npm install @teppen/react-auth
```

対応している React のバージョンは **18.2 以上 / 19** です。  
`react` と `react-dom` は peerDependencies のため、利用するアプリ側でインストールしてください。

### 2. 環境変数を設定する (初回のみ)

下記の環境変数を設定する。  
Next.js の場合は、`next.config.js`に環境変数を指定することで、環境変数を定義できる。

#### Next.js の場合の環境変数設定方法

```js
/** @type {import('next').NextConfig} */
const nextConfig = {
  env: {
    HOST_AUTH_APP: "localhost",
    PROTOCOL_AUTH_APP: "http",
  },
};

module.exports = nextConfig;
```

#### 環境変数一覧

| 環境変数名        | 説明                                                 | 必須 or 任意 | デフォルト値  | 例                      |
| ----------------- | ---------------------------------------------------- | ------------ | ------------- | ----------------------- |
| HOST_RESOURCE_APP | 認証ライブラリを利用するアプリケーションのホスト名   | 必須         | -             | nginx:81                |
| HOST_AUTH_APP     | 認証アプリのホスト名                                 | 必須         | -             | authentication.test.com |
| KEY_ACCESS_TOKEN  | アクセストークン保存用のローカルストレージのキー     | 任意         | access_token  | access_token            |
| KEY_REFRESH_TOKEN | リフレッシュトークン保存用のローカルストレージのキー | 任意         | refresh_token | refresh_token           |
| PATH_REFRESH_PAGE | トークンリフレッシュ用のページのパス                 | 任意         | /refresh      | /refresh                |
| PROTOCOL_AUTH_APP | 認証アプリの通信プロトコル                           | 任意         | https         | http                    |
| PORT_AUTH_APP     | 認証アプリの通信ポート                               | 任意         | -             | 8080                    |

### 4. リフレッシュ用のページを追加

認証アプリとやり取りをして、トークンの設定やリフレッシュを行うページが必要となる。
デフォルトでは、`/refresh`ページがそのためのページとして扱わられる。  
※ このページは環境変数にて変更は可能。

このページは以下の通り作成する必要がある。
※ 今回は、Next.js の App Router を想定し、ファイル`src/app/refresh/page.tsx`に記載するものとする。

```tsx
"use client";

import { RefreshPage } from "@teppen/react-auth";

export default RefreshPage;
```

<br>

## ライブラリの利用方法

### リソース API の呼び出し用関数

リソース API の呼び出し用に、3 つの Axios インスタンスを準備している。
これらの使い方は一般的な Axios と同様である。

#### axiosPublic

認証なしの API を呼び出すための Axios インスタンス。  
通常の Axios と使い方や動作は変わらない。

#### axiosPrivate

認証保護ありの API を呼び出すための Axios インスタンス。  
自動で API とトークンのやり取りを実行する。

また、トークンの有効期限が切れている場合に、自動でリフレッシュを行う。  
また、リフレッシュが失敗した場合に、自動でサインイン画面へ遷移する。

#### axiosPrivateNoRedirect

認証保護ありの API を呼び出すための Axios インスタンス。  
自動で API とトークンのやり取りを実行する。

また、トークンの有効期限が切れている場合に、自動でリフレッシュを行う。  
ただし、リフレッシュが失敗した場合は、それ以降のエラー対応を実施しない。(自動でサインイン画面に遷移しない)

未認証ユーザも利用するページで`axiosPrivate`を利用すると、未認証ユーザは毎回サインイン画面に遷移させられてページの参照すらできない。  
未認証ユーザも参照してよいページでは、`axiosPrivateNoRedirect`を利用することとなる。

### サインイン画面へのリダイレクト

ユーザをサインイン画面に遷移させたい場合に利用するための`redirectSignInPage`関数を準備している。  
この関数を利用することで、認証アプリのサインイン画面へユーザを遷移させることができる。  
(参考: `axiosPrivate`は内部でこの関数を利用している。)

もし、認証アプリ側で既にサインイン済みの場合は、自動でリダイレクトを数回したのち、リソースアプリ側も自動でサインイン状態となる仕様である。

### 認証済みユーザと未認証ユーザが利用するページを作成する場合

認証済みユーザと未認証ユーザの両方が利用するページの場合、認証ユーザのみに表示したい情報、未認証ユーザのみに表示したいコンポーネント等が発生しうる。

そのために、認証状態をページ全体で管理するために、`AuthenticationProvider`を利用する必要がある。

`AuthenticationProvider`を対象のページのレイアウトに組み込むことで、ページ全体で認証状態を管理することが可能。  
Next.js の全てのページに適用した場合の例は以下の通り。(`src/app/layout.tsx`)

```tsx
import { AuthenticationProvider } from "@teppen/react-auth";
import "./globals.css";
import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Create Next App",
  description: "Generated by create next app",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en">
      <body>
        <AuthenticationProvider>{children}</AuthenticationProvider>
      </body>
    </html>
  );
}
```

これにより、ページ内の各コンポーネントにて、ライブラリで提供している以下のコンポーネントや関数を利用することが可能となる。

#### AuthenticationProvider 内で利用可能なコンポーネント

| コンポーネント         | 説明                                                                               |
| ---------------------- | ---------------------------------------------------------------------------------- |
| SwitchBySignedInStatus | 認証済みユーザと未認証済みユーザで表示するコンポーネントを切り替えるコンポーネント |
| DisplayOnlySignedIn    | 認証済みユーザのみにコンポーネントを表示するコンポーネント                         |
| DisplayOnlyNotSignedIn | 未認証ユーザのみにコンポーネントを表示するコンポーネント                           |

#### AuthenticationProvider 内で利用可能な関数

| 関数              | 説明                               | 戻り値                                            |
| ----------------- | ---------------------------------- | ------------------------------------------------- |
| useAuthentication | 認証済みのユーザ情報を取得する関数 | signedIn: boolean<br>payload: TAccessTokenPayload |

<br>

### 認証済みユーザしか利用できないページを作成する場合

`axiosPrivate`関数を利用してリソース API のリクエストを実行することで、エラーコード `401`が返ってきた場合に、自動的にリフレッシュ & サインイン画面へのリフレッシュが実行される。

`AuthenticationProvider`などを利用することは必須ではない。  
ただし、`AuthenticationProvider`と`useAuthentication`を利用することで、ユーザの認証情報を簡単に取得することも可能である。  
※ `useSWRGetUserInfo`でも同じ情報を取得可能。この場合、`AuthenticationProvider`は不要

## 対応する認証アプリの版

| react-auth | 認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)） | 備考 |
| --- | --- | --- |
| 0.4.x の `/sso` | 1.5.0 以上の 1.x。`OIDC_ENABLED=true` | サーバーは、共通の決まりに合うライブラリ（FastAPI なら `fastauth` 0.4.0 以上） |
| 0.3.x、0.4.x の `/sso` でないほう | 1.x | リフレッシュ用のページに URL でリフレッシュトークンを渡す流れを使う。この流れは 2.0.0 でなくす予定（認証アプリの `docs/roadmap.md`） |

## 0.4.0 での変更点（未公開）

- 認証アプリの SSO でサインインする入口（`@teppen/react-auth/sso`）を足した。`@teppen/react-auth` は変わらない

## 0.3.1 での変更点

- 置き場所を IT-TEPPEN/authentication の `libs/react-auth` から、IT-TEPPEN/auth の `clients/react-auth` に移した。使い方は変わらない
- 依存の下限を、既知の脆弱性が直った版に上げた（`axios` 1.20.0 以上、`@babel/runtime` 7.26.10 以上）

## 0.3.0 での変更点（0.2.x から上げる場合）

- `useAuthentication()` の `payload` の型が `TAccessTokenPayload | undefined` になった。ログインしていないときは値が無いため、`payload?.name` のように書く
- swr をライブラリに同梱せず、アプリと同じ swr を使うようになった
  - アプリ側の `SWRConfig` の設定（`refreshInterval`、`onError` など）が、ログイン情報の取得にも効く（`suspense` だけはライブラリ側で無効にしている）
  - アプリで swr を使っている場合は、2.3 以上にしておくと 1 つにまとまる

## npm への公開方法（メンテナー向け）

GitHub Actions の「Publish react-auth」ワークフロー（`.github/workflows/publish-react-auth.yml`）で公開する。認証は npm の Trusted Publishing を使うため、npm トークンは不要。

事前に（初回のみ）npmjs.com の `@teppen/react-auth` → Settings → Trusted Publisher で次を登録しておくこと。

| 項目 | 値 |
| --- | --- |
| Publisher | GitHub Actions |
| Organization or user | IT-TEPPEN |
| Repository | auth |
| Workflow filename | publish-react-auth.yml |

1. `package.json` の `version` を上げ、この README の「対応する認証アプリの版」と変更点を直して、`main` にマージする
2. Actions 画面で「Publish react-auth」→「Run workflow」を `main` で実行する（`dry-run` にチェックすると公開せずに確認だけ行う）
3. 公開に成功すると、ワークフローがそのコミットにタグ `react-auth-v<版>` を付ける。タグを push しても公開は始まらない

公開済みのバージョン（npm にあるか、タグがある）を指定した場合と、`main` に入っていないコミットを指定した場合は、公開せずにエラーで止まる。
