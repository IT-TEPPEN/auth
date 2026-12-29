# リソースアプリ API 保護ライブラリ

認証機能を提供するライブラリ。  
認証部分を別で起動しているアプリケーションで行い、リソースアプリの API の保護を実装するためのライブラリである。

## 利用方法

### 1. pip で本ライブラリをインストールする

```bash
pip install teppen-fastauth
```

### 2. 環境変数を設定する

| 環境変数名        | 説明                                                    | 必須 or 任意 | デフォルト値 | 例                           |
| ----------------- | ------------------------------------------------------- | ------------ | ------------ | ---------------------------- |
| HOST_RESOURCE_APP | リソースアプリのホスト名。`decode_v2` などを使わず、`AUTH_APP_ID` か `AUTH_API_IDENTIFIER` を設定したアプリは要らない | 必須         | -            | resource-app.test.com        |
| JWKS_ENDPOINT     | 認証アプリが提供している JWKS の API エンドポイント URL | 必須         | -            | http://nginx/api/tokens/jwks |

### 3. プログラムに組み込む

保護したい API の関数の引数に`payload: PayloadV2 = Depends(decode_v2)`を追加すれば、保護が可能。  
実際の最小のプログラムは以下の通り。

```py
from fastapi import FastAPI, Depends
from fastauth import PayloadV2, decode_v2

app = FastAPI()

@app.get("/")
def root(payload: PayloadV2 = Depends(decode_v2)):
    return {"message": "Hello World"}
```

このライブラリは、HTTP ヘッダーに含まれる Bearer トークンにて認証確認を行う。  
そのため、トークンの受け渡しのために、フロントエンド側のプログラムが必要。  
これに関してもライブラリ化しているため、そちらを利用されたし。

## シングルサインオンでサインインする

認証アプリの `OIDC_ENABLED=true` のときに使える。トークンはアプリのサーバーだけが持ち、ブラウザには、JavaScript から読めない Cookie だけを渡す。管理者の承認は要らない。

1. 持ち主が、認証アプリで SSO の設定を作り（`client_type` は `confidential`、サインインの戻り先は `<アプリの URL>/auth/callback`、サインアウトの戻り先は `<アプリの URL>/`。末尾の `/` も要る）、`client_secret` を発行する。
2. 環境変数を設定する。

   | 環境変数名 | 説明 | 例 |
   | --- | --- | --- |
   | AUTH_ISSUER_URL | 認証アプリの公開 URL（「アプリの承認」と同じ） | https://auth.example.com |
   | AUTH_APP_ID | 認証アプリでの、アプリの ID | app-3Fq9LmT2 |
   | AUTH_CLIENT_SECRET | 1 で発行した値。秘密なので、リポジトリに入れない | auth_cs_… |
   | AUTH_APP_URL | ブラウザから見た、このアプリの URL（末尾の `/` なし） | https://orders.example.com |
   | AUTH_SESSION_STORE | サインイン状態の置き場（3）。`モジュール:変数` | app.sessions:session_store |

3. サインイン状態の置き場（`SessionStore`）を用意する。[書き方と例](https://github.com/IT-TEPPEN/auth/tree/main/clients/auth-core#サインイン状態の置き場)

4. プログラムに組み込む。

   ```py
   from fastauth import Person, authorize, sign_in_router

   app.include_router(sign_in_router())

   @app.get("/orders")
   def orders(who: Person = Depends(authorize(Person))):
       ...
   ```

画面は、401 が返ったら `/auth/sign-in?return_to=<戻りたいパス>` に移る。認証アプリにサインイン済みなら、画面を出さずに戻ってくる。

`sign_in_router` は、画面のために次の API も作る。

| API | すること |
| --- | --- |
| `GET /auth/me` | サインインしている人を JSON で返す。いなければ 401 |
| `POST /auth/sign-out` | アプリからサインアウトし、`{"next_url": …}` を返す。画面がこの URL に移ると、認証アプリからもサインアウトして、アプリのトップに戻る |

- サインアウトすると、認証アプリの SSO でサインインしたほかのアプリも、5 分以内にサインアウトになる。
- 5 分ごとに認証アプリへ確かめる。無効になった人や、認証アプリでサインアウトした人は、5 分以内に 401 になる。認証アプリに確かめられない間は 503 を返す。
- GET・HEAD・OPTIONS 以外は、このアプリの画面からの呼び出し（`Origin` ヘッダーが `AUTH_APP_URL` と同じ）だけを通す。ほかは 403。
- 同じホスト名でポートだけが違うアプリとは、Cookie が共有される。アプリごとにホスト名を分ける。

## 通す相手を決める（`authorize`）

API ごとに、通す相手を書く。書いた相手だけが通る。

```py
from typing import Union
from fastapi import Depends
from fastauth import Person, SystemUser, authorize

# 人。画面からだけ
@app.get("/settings")
def settings(who: Person = Depends(authorize(Person))): ...

# 人。画面からも、ほかのアプリ経由でも
@app.get("/orders")
def orders(who: Person = Depends(authorize(Person, scopes=["orders:read"]))): ...

# システムユーザーだけ
@app.post("/import")
def import_orders(who: SystemUser = Depends(authorize(SystemUser, scopes=["orders:write"]))): ...

# どちらも
@app.get("/summary")
def summary(who: Union[Person, SystemUser] = Depends(authorize(Person, SystemUser, scopes=["orders:read"]))): ...
```

| 項目 | `Person`（人） | `SystemUser`（システムユーザー。人はいない） |
| --- | --- | --- |
| `id` | その人の ID | システムユーザーの ID（`sysuser-…`） |
| `client_id` | 呼んできたアプリの ID。画面から直接なら `None` | 呼んできたアプリの ID |
| `scopes`・`jti` | そのアプリのトークンのスコープと ID。直接なら、空と `None` | 同じ |
| `profile` | 画面から直接のときだけ：`email`・`name`・`last_name`・`first_name`・`employee_num`・`phs_number`・`organizations`（`id`・`name`・`full_name` の一覧）。ほかのアプリ経由なら `None` | ない |
| `token_for(API)` | その人として、ほかのアプリの API を呼ぶトークン | ない |

- `scopes` を書くと、ほかのアプリに開く。書かなければ、ほかのアプリは通らない。
- 何も書かないか、`SystemUser` に `scopes` を書き忘れると、起動しない。
- どのデータを見せてよいかは、このライブラリは確かめない。`who` を見て、アプリが決める。
- 認証アプリでプロフィールを登録していない人は、氏名と番号が `None`。`organizations` は、持ち主が認証アプリの画面で `own-organization:read` を「人の代わり」として申し込むまで `None`。
- 監査ログに `client_id`・`id`・`jti` を残すと、`jti` から、認証アプリがトークンを出したときの記録をたどれる。
- 引数の型（`who: Person`）は、`authorize` に書いた相手と同じにする。違っていても、型チェックでは見つからない。
- 古い形のトークン（`decode_v2`）は受けない。
- 画面から直接来た人は、サインインしていなければ 401。ほかのアプリは、トークンが正しくなければ 401、スコープが足りないか、書いていない相手なら 403。認証アプリに確かめられなければ 503。

画面から来た人を通すには「シングルサインオンでサインインする」、ほかのアプリを通すには「ほかのアプリに API を提供する」の設定が要る。

## 来た人として、ほかのアプリの API を呼ぶ

システムユーザーとして呼ぶとき（下の「ほかのアプリの API を呼ぶ」）と違い、呼ばれたアプリには、その人からの呼び出しとして届く。

1. 持ち主が、認証アプリのアプリの画面で、呼ぶ API のスコープを「人の代わり」で申し込む。許すかは、その API の持ち主が決める。
2. 呼ぶ API の識別子と、そこで使うスコープを書き、環境変数 `AUTH_OTHER_APIS`（`モジュール:変数`。例：`app.apis:other_apis`）で渡す。

   ```py
   # app/apis.py
   from fastauth import OtherApi

   STOCK = OtherApi("https://auth.example.com/apis/api-3Fq9LmT2", "items:read")
   other_apis = [STOCK]
   ```

3. `token_for` でトークンを受け取って呼ぶ。来た人が画面から直接でも、ほかのアプリ経由でも、同じ書き方。

   ```py
   @app.get("/stock")
   def stock(who: Person = Depends(authorize(Person, scopes=["orders:read"]))):
       headers = {"Authorization": f"Bearer {who.token_for(STOCK)}"}
       return requests.get("https://stock.example.com/api/items", headers=headers, timeout=10).json()
   ```

- 画面から直接来た人は、サインインのときに、書いた API すべての同意をまとめて求める。API かスコープを書き足すと、サインイン済みの人も、次の操作でサインインに移る（認証アプリにサインイン済みなら、必要なときに同意画面だけが出る）。
- ほかのアプリ経由で来た人として、さらに次の API を呼ぶ（例：勤怠 → 経費 → 会計の、経費）には、「アプリの承認」も要る。本人の同意画面は出ない。
- **人から来た操作では、必ず `who.token_for` を使う。** アプリのシステムユーザーで呼ぶと、その人には見えないはずのデータまで取れてしまう。`SystemUser` から呼ばれたときは `token_for` がない。次の API も、アプリ自身のシステムユーザーで呼ぶ。
- トークンは 5 分まで使い回し、ライブラリが取り直す。アプリで保管しない。ブラウザにも渡さない。
- 許されたスコープだけが渡る。足りないと、呼んだ API が 403 を返す。1 つも許されていない API なら、`token_for` が 403 で終える。
- サインインや許可が続いていなければ 401、認証アプリからトークンを取れない（承認が済んでいないときも）なら 503 で終える。503 のわけはログに出る。
- サインインしたあとに API の持ち主が許したときは、その人がサインインし直すと使えるようになる。
- トークンは、送った相手がそのまま使える。識別子と違うアプリの URL に送らない。
- `token_for` は、認証アプリの答えを待つ。`async def` の関数では、`starlette.concurrency.run_in_threadpool(who.token_for, STOCK)` で呼ぶ。

## アプリの承認

認証アプリの API をアプリとして呼ぶには、認証アプリの管理者にアプリを承認してもらう（0.4.0 から。認証アプリは 1.4.0 の次の版から）。鍵を作ること・公開鍵を認証アプリに見せること・承認されたかを聞くことは、このライブラリがする。

1. 認証アプリの画面でアプリを作る。「アプリの URL」に、このアプリを開く URL を入れる。
2. 鍵の置き場を、変数として 1 つのファイルに書く（例：`myapp/keys.py`）。

   ```py
   from fastauth import file_key_store

   key_store = file_key_store("/data/auth/app-key.json")
   ```

3. 環境変数を設定する。`AUTH_KEY_STORE` には `AUTH_APP_ID` も要る（足りなければ起動しない）。

   | 環境変数名 | 説明 | 例 |
   | --- | --- | --- |
   | AUTH_APP_ID | 認証アプリが払い出したアプリの ID | app-7Kq2mXw9 |
   | AUTH_ISSUER_URL | 認証アプリの公開 URL（認証アプリの `ISSUER_URL` と同じ値）。通信の宛先は、今までどおり `JWKS_ENDPOINT` のホスト | https://auth.example.com |
   | AUTH_KEY_STORE | 2 の変数。`モジュール:変数` | myapp.keys:key_store |

4. 承認の画面を足す。

   ```py
   from fastauth import auth_setup_router

   app.include_router(auth_setup_router())
   ```

   アプリの URL のすぐ下で、`/auth-setup` と `/auth-setup/jwks.json` が開けるようにする。認証アプリのサーバーからつながり、サインインを求めないこと。

5. アプリの持ち主が、認証アプリのアプリの画面の「承認」で、リポジトリの URL を入れて申し込む。このとき認証アプリが、`/auth-setup/jwks.json` から公開鍵を取る。
6. 管理者が承認すると、鍵が使えるようになる。`/auth-setup` に「承認済み」と出る。

どちらのページも、サインインなしで誰が開いてもよい。出すのは公開してよい情報だけで、開いても、申し込んだ鍵と承認された鍵は変わらない。

鍵を入れ替えるときも、認証アプリの画面で「鍵を入れ替える」を押して、同じように承認してもらう。承認されるまでは、いまの鍵を使う。

### URL のないアプリ（バッチなど）

画面（上の 4）の代わりに、コマンドで公開鍵を出す。鍵の置き場と環境変数の設定は同じで、認証アプリの「アプリの URL」は空けておく。

1. バッチが動く環境（同じ置き場を読み書きできるところ）で、公開鍵を出す。

   ```bash
   python -m fastauth public-key
   ```

2. 持ち主が、認証アプリのアプリの画面の「承認」に、出た公開鍵とリポジトリの URL を入れて申し込む。**貼るのは、自分のアプリが出した公開鍵だけにする。** ほかの人から渡された鍵を貼ると、その人がこのアプリになりすませる。
3. 管理者が承認したかを確かめる。承認されていれば 0、まだなら 1、認証アプリに聞けなければ 2 で終わる。

   ```bash
   python -m fastauth status
   ```

鍵を入れ替えるときは、1 からもう一度する。URL のあるアプリの一部として動くバッチには、このコマンドは要らない。アプリの鍵の置き場を共有する。

### 困ったとき

| こうなったら | すること |
| --- | --- |
| 鍵をなくした・保存した内容が壊れた | もう一度申し込む。新しい鍵は自動で作る |
| 認証アプリでは承認待ちか承認済みなのに、`/auth-setup` は「承認前」 | サーバーごとに違う鍵を持っている。鍵の置き場を共有して、もう一度申し込む |
| 鍵がもれた | 先に、管理者に承認を外してもらう（外すまで、もれた鍵が使える）。鍵の置き場の中身を消してから、もう一度申し込む |

### 鍵の置き場

秘密の鍵を置く場所は、必ず指定する。**コンテナを作り直しても消えず、アプリのすべてのサーバーが同じものを読み書きする場所にする。** そうでないと、承認をやり直すことになる。ファイル・PostgreSQL・AWS Secrets Manager は、ライブラリの関数で使える。

PostgreSQL（表はアプリが作る。鍵は AWS KMS で暗号化して入れる）：

```sql
CREATE TABLE app_keys (app_id text PRIMARY KEY, ciphertext bytea NOT NULL);
```

```py
import os

import boto3
import psycopg
from fastauth import postgres_key_store

# psycopg2 も同じ。SQLAlchemy なら engine.raw_connection を渡す
key_store = postgres_key_store(
    lambda: psycopg.connect(os.environ["DATABASE_URL"]),
    os.environ["AUTH_APP_ID"],
    boto3.client("kms"),
    "alias/myapp",  # KMS の鍵の別名か ARN
)
```

AWS Secrets Manager：

```py
import boto3
from fastauth import aws_secrets_manager_key_store

key_store = aws_secrets_manager_key_store(boto3.client("secretsmanager"), "myapp/app-key")  # シークレットの名前か ARN
```

- PostgreSQL に置くときの KMS の鍵は、アプリごとに作る（対称キー）。アプリの IAM ロールに、その鍵への `kms:Encrypt` と `kms:Decrypt` を許す。認証アプリの `KMS_KEY_ID` の鍵は使わない。別の KMS の鍵に替えるときは、`app_keys` の行を消して、もう一度承認を申し込む。
- AWS Secrets Manager のシークレットは、値のないまま先に作っておく（ライブラリは作らない）。自動ローテーションは付けない。アプリの IAM ロールに、`secretsmanager:GetSecretValue` と `secretsmanager:PutSecretValue`（カスタマー管理の KMS キーを使うなら、`kms:Decrypt` と `kms:GenerateDataKey` も）を許す。
- ほかの場所に置くなら、`KeyStore(read=…, write=…)` を渡す（`read` は、まだなければ `None` を返す。`write` は、渡された文字列で丸ごと置き換える）。

## ユーザーと組織を読む

`get_user`・`get_users`・`get_organization`・`get_organizations` は、承認されたアプリでは、システムユーザーのトークンを自動で取り、付けて呼ぶ。

1. アプリの承認を済ませる（上）。
2. 持ち主が、認証アプリのアプリの画面で、認証アプリの API のスコープを「システムユーザー」として申し込む。ユーザーを読むなら `users:read`、組織を読むなら `organizations:read`。
3. 持ち主が、システムユーザーを作り、2 のスコープを割り当てる。
4. システムユーザーの ID を、環境変数 `AUTH_SYSTEM_USER_ID` に設定する（例：`sysuser-…`）。

`AUTH_KEY_STORE` を設定していなければ、今までどおりトークンなしで呼ぶ。設定したら、トークンが取れないときにトークンなしへ切り替えることはない。

| 結果 | 返すもの |
| --- | --- |
| 相手がいない（`get_user`・`get_organization`） | `None` |
| アプリが承認されていない | `AppNotApprovedException` |
| トークンを断られた（スコープが割り当てられていない、システムユーザーが止まっているなど） | `RefusedByAuthAppException` |
| ほかの理由で読めない（401・403・500 など） | `AuthenticationServerException`（上の 2 つも、この一種） |

## ほかのアプリの API を呼ぶ

```py
import requests
from fastauth import ApiAuth

stock_api = ApiAuth("https://auth.example.com/apis/api-3Fq9LmT2")  # 呼ぶ API の識別子

requests.get("https://stock.example.com/items", auth=stock_api, timeout=10)
```

準備は「ユーザーと組織を読む」と同じ。2 では、認証アプリの API の代わりに、呼ぶ API のスコープを申し込む。申し込みを許すかは、その API の持ち主が決める。

- その API 宛てのトークンと、トレース ID（下の「アプリをまたいでログをたどる」）を付けて送る。トークンは期限の前まで使い回す。
- 401 で断られたら、トークンを取り直して 1 回だけ送り直す。それでも断られたときと、403 などは、答えをそのまま返す。
- トークンが取れないときは、送らずに例外にする。種類は「ユーザーと組織を読む」の表と同じ。
- システムユーザーは、`AUTH_SYSTEM_USER_ID` のものを使う。API ごとに分けるときは、`ApiAuth(識別子, system_user_id="sysuser-…")` と書く。
- トークンは、書いた URL の相手に渡る。識別子と違うアプリの URL を書かない。`requests.Session` の `auth` に入れるなら、その API だけを呼ぶ Session にする。

## ほかのアプリに API を提供する

ほかのアプリが認証アプリで取ったトークン（`/oauth2/token`）を確かめ、宛先とスコープが合う呼び出しだけを通す。管理者の承認は要らない。

1. 持ち主が、認証アプリのアプリの画面で、API とスコープを登録する。
2. 環境変数を設定する。

   | 環境変数名 | 説明 | 例 |
   | --- | --- | --- |
   | AUTH_ISSUER_URL | 認証アプリの公開 URL（「アプリの承認」と同じ） | https://auth.example.com |
   | AUTH_API_IDENTIFIER | 認証アプリの画面に出る、API の識別子 | https://auth.example.com/apis/api-3Fq9LmT2 |

3. API の `authorize` に、必要なスコープを `scopes` で書く（「通す相手を決める」）。

## アプリをまたいでログをたどる

1 回の操作で複数のアプリが動いたとき、各アプリのログを同じ ID（トレース ID）で探せるようにする。

```py
import logging
from fastauth import TraceIdFilter, TraceMiddleware, trace_headers

app.add_middleware(TraceMiddleware)

handler = logging.StreamHandler()
handler.addFilter(TraceIdFilter())
handler.setFormatter(logging.Formatter("%(asctime)s %(levelname)s trace_id=%(trace_id)s %(message)s"))
logging.basicConfig(level=logging.INFO, handlers=[handler])
```

- `TraceMiddleware` は、呼んできたアプリのトレース ID を受け継ぐ。なければ、リクエストごとに新しく作る。ほかの `add_middleware` より後に書くと、ほかのミドルウェアのログにも付く。
- `get_user` など、このライブラリから認証アプリへの呼び出しには自動で付く。
- `ApiAuth` で呼ぶときも自動で付く。それ以外の方法で社内のアプリを呼ぶときは、自分で付ける：`requests.get(url, headers=trace_headers())`。社外のサイトには付けない。
- バッチでは、処理の始めに `start_trace()` を呼ぶ。
- 自分で作ったスレッドには引き継がれない。`contextvars.copy_context().run` で渡す。
- トレース ID は外から来るので、偽れる。ログを結ぶことにだけ使い、認証・認可には使わない。
- uvicorn が自分で出すログ（アクセスログと、捕まえなかった例外）は、uvicorn のログの設定で同じフィルターを付ける。

## 対応する Python と認証アプリの版

| fastauth | Python | 認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)） |
| --- | --- | --- |
| 0.4.x（未公開） | 3.10 以上 | 1.x（アプリの承認とトークンは、1.4.0 の次の版から） |
| 0.3.x | 3.10 以上 | 1.x |
| 0.2.x | 3.10 以上 | 1.x（`AuthClientV2` は 1.4.0 まで） |

- 認証アプリの API の認証を必須にする（`API_AUTH_REQUIRED=true`。認証アプリの `docs/roadmap.md` の A6）と、`get_user`・`get_users`・`get_organization`・`get_organizations` は、0.4.0 以上で承認を受けたアプリだけが使える。

## 0.4.0 での変更点（未公開）

- シングルサインオンでサインインする仕組み（`sign_in_router`）と、環境変数 `AUTH_CLIENT_SECRET`・`AUTH_APP_URL`・`AUTH_SESSION_STORE` を足した。依存に `teppen-auth-core` が増えた
- 来た人として、ほかのアプリの API を呼ぶ仕組み（`Person.token_for`）と、環境変数 `AUTH_OTHER_APIS` を足した
- アプリの承認（`auth_setup_router` と、コマンド `python -m fastauth`）と、環境変数 `AUTH_APP_ID`・`AUTH_ISSUER_URL`・`AUTH_KEY_STORE`・`AUTH_SYSTEM_USER_ID` を足した。鍵は、ファイル・PostgreSQL・AWS Secrets Manager に置ける
- `get_user` などが、承認されたアプリではトークンを付けて呼ぶ
- ほかのアプリの API を呼ぶ仕組み（`ApiAuth`）を足した
- 画面の人・ほかのアプリ経由の人・システムユーザーのうち、API ごとに書いた相手だけを通す仕組み（`authorize`）と、環境変数 `AUTH_API_IDENTIFIER` を足した
- アプリをまたいでログをたどる仕組み（`TraceMiddleware`・`TraceIdFilter`・`trace_headers`・`start_trace`）を足した
- `AUTH_APP_ID` か `AUTH_API_IDENTIFIER` を設定したアプリは、`HOST_RESOURCE_APP` がなくても起動する。そのときは、`decode_v2` などはどのトークンも受け付けない
- **承認を使わないアプリでも変わること**
  - `get_user`・`get_organization` は、断られたとき（401・403 など）に `None` ではなく例外にする。`None` は、相手がいない（404）ときだけ
  - `get_users`・`get_organizations` は、断られたときに、型の検証エラーではなく `AuthenticationServerException` にする
  - `phs_number`（内線番号）が空のユーザーを読めるようにした。値は `None` になる
  - 30 秒答えがなければ、待つのをやめる

## 0.3.0 での変更点

- `AuthClientV2` をなくした。認証アプリが、アクセスキーでトークンを出す古いシステムユーザーの機能（`/api/v2/tokens`）を 1.4.0 の次の版でなくすため

## 0.2.3 での変更点

- 置き場所を IT-TEPPEN/authentication の `libs/fastauth` から、IT-TEPPEN/auth の `clients/fastauth` に移した。使い方とコードは変わらない
- 対応する Python を 3.10 以上と明記した（パッケージの情報に `requires-python` を入れた）

## 開発（メンテナー向け）

```bash
cd clients/fastauth
pip install -e ../auth-core -e . -r requirements-test.txt

pytest tests/unit         # 単体テスト（認証アプリは要らない）

# 認証アプリのイメージに向けたテスト（Docker が要る。apitest と同じ仕組みで起動する）
docker build -t auth:local ../..
pip install -r ../../apitest/requirements.txt
pytest tests/integration  # TARGET_IMAGE=iteppen/auth:1 などで対象を変えられる
```

`tests/unit` と `tests/integration` は、別々に実行する（`fastauth` は読み込んだときに環境変数を読むので、向き先が違うテストを 1 回の実行に混ぜられない）。

## PyPI への公開方法（メンテナー向け）

GitHub Actions の「Publish fastauth」ワークフロー（`.github/workflows/publish-fastauth.yml`）で公開する。PyPI の Trusted Publishing を使うため、API トークンは不要。

事前に（初回のみ）PyPI の `teppen-fastauth` → Manage → Publishing → 「Add a new publisher」（GitHub）で、次を登録しておくこと。

| 項目 | 値 |
| --- | --- |
| Owner | IT-TEPPEN |
| Repository name | auth |
| Workflow name | publish-fastauth.yml |
| Environment name | （空） |

1. `pyproject.toml` の `version` を上げ、この README の対応表と変更点を直して、`main` にマージする
2. Actions 画面で「Publish fastauth」→「Run workflow」を `main` で実行する（`dry-run` にチェックすると公開せずに確認だけ行う）
3. 公開に成功すると、ワークフローがそのコミットにタグ `fastauth-v<版>` を付ける。タグを push しても公開は始まらない

公開の前に、単体テストと、公開済みの認証アプリのイメージ（`iteppen/auth:1`）に向けたテストを流す。公開済みのバージョン（PyPI にあるか、タグがある）を指定した場合と、`main` に入っていないコミットを指定した場合は、公開せずにエラーで止まる。

