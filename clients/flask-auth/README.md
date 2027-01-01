# teppen-flask-auth

Flask と Dash のアプリに、認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)）のシングルサインオンでサインインする。認証アプリの `OIDC_ENABLED=true` のときに使える。

Python 3.10 以上、Flask 3 以上。認証アプリは 1.5.0 以上の 1.x。

## 使い方

1. 入れる。

   ```bash
   pip install teppen-flask-auth         # Flask
   pip install "teppen-flask-auth[dash]" # Dash
   ```

2. 持ち主が、認証アプリで SSO の設定を作り（`client_type` は `confidential`、サインインの戻り先は `<アプリの URL>/auth/callback`、サインアウトの戻り先は `<アプリの URL>/`。末尾の `/` も要る）、`client_secret` を発行する。
3. 環境変数を設定する。

   | 環境変数名 | 説明 | 例 |
   | --- | --- | --- |
   | AUTH_ISSUER_URL | 認証アプリの公開 URL | https://auth.example.com |
   | AUTH_APP_ID | 認証アプリでの、アプリの ID | app-3Fq9LmT2 |
   | AUTH_CLIENT_SECRET | 2 で発行した値。秘密なので、リポジトリに入れない | auth_cs_… |
   | AUTH_APP_URL | ブラウザから見た、このアプリの URL（末尾の `/` なし） | https://orders.example.com |

4. サインイン状態の置き場（`SessionStore`）を用意する。[書き方と例](https://github.com/IT-TEPPEN/auth/tree/main/clients/auth-core#サインイン状態の置き場)
5. アプリに組み込む。

### Flask

```py
from flask import Flask
from teppen_flask_auth import Person, add_sign_in, authorize, require_sign_in

from app.sessions import session_store

app = Flask(__name__)
add_sign_in(app, session_store)
app.before_request(require_sign_in)  # アプリ全体で、サインインを求める

@app.get("/")
@authorize(Person)
def top(who: Person):
    return f"{who.profile.name} さん"
```

だれが来たかを使う関数には `authorize` を付ける（下の「通す相手を決める」）。一部だけで求めるときは、`app.before_request` をやめ、`authorize` だけにするか、Blueprint の `before_request` に `require_sign_in` を渡す。

### Dash

```py
from dash import Dash, Input, Output, html
from teppen_flask_auth import Person, authorize
from teppen_flask_auth.dash import add_sign_in_to_dash

from app.sessions import session_store

app = Dash(__name__)
add_sign_in_to_dash(app, session_store)  # アプリ全体で、サインインを求める
app.layout = html.P(id="user")

@app.callback(Output("user", "children"), Input("user", "id"))
@authorize(Person)
def show_user(who: Person, _):
    return f"{who.profile.name} さん"
```

- `authorize` は、コールバックに付ける。レイアウトの関数には付けない（Dash は、起動や準備のときにも呼ぶため）。
- 画面を開いたままサインインが切れたら、次の操作でサインインに移り、同じ画面に戻る。その操作はやり直しになる。
- Flask で動く Dash だけに対応している（FastAPI や Quart で動かす Dash は使えない）。

### サインアウト

`/auth/sign-out` に POST するフォームを置く。認証アプリからもサインアウトして、アプリのトップに戻る。

```html
<form method="post" action="/auth/sign-out"><button>サインアウト</button></form>
```

Dash では `html.Form(html.Button("サインアウト"), action="/auth/sign-out", method="post")`。

## 通す相手を決める（`authorize`）

関数ごとに、通す相手を書く。書いた相手だけが通り、だれが来たかを最初の引数（`who`）で受け取る。

```py
from typing import Union
from teppen_flask_auth import Person, SystemUser, authorize

# 人。画面からだけ
@app.get("/settings")
@authorize(Person)
def settings(who: Person): ...

# 人。画面からも、ほかのアプリ経由でも
@app.get("/orders/<int:number>")
@authorize(Person, scopes=["orders:read"])
def order(who: Person, number: int): ...

# システムユーザーだけ
@app.post("/import")
@authorize(SystemUser, scopes=["orders:write"])
def import_orders(who: SystemUser): ...

# どちらも
@app.get("/summary")
@authorize(Person, SystemUser, scopes=["orders:read"])
def summary(who: Union[Person, SystemUser]): ...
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
- `authorize` は、`@app.get` や `@app.callback` のすぐ下に書く。Dash でほかのアプリに開く API は、`@app.server.get(…)` の下に書く。
- `authorize` を付けた関数は、`require_sign_in` ではなく、`authorize` に書いた相手で決まる。
- 画面を開く GET で、サインインしていなければ、サインインに移る。それ以外は 401。ほかのアプリは、トークンが正しくなければ 401、スコープが足りないか、書いていない相手なら 403。認証アプリに確かめられなければ 503。

## 来た人として、ほかのアプリの API を呼ぶ

1. 持ち主が、認証アプリのアプリの画面で、呼ぶ API のスコープを「人の代わり」で申し込む。許すかは、その API の持ち主が決める。
2. 呼ぶ API の識別子と、そこで使うスコープを書き、`add_sign_in`（Dash は `add_sign_in_to_dash`）に渡す。

   ```py
   from teppen_flask_auth import OtherApi, add_sign_in

   STOCK = OtherApi("https://auth.example.com/apis/api-3Fq9LmT2", "items:read")
   add_sign_in(app, session_store, [STOCK])
   ```

3. `token_for` でトークンを受け取って呼ぶ。来た人が画面から直接でも、ほかのアプリ経由でも、同じ書き方。

   ```py
   @app.get("/stock")
   @authorize(Person, scopes=["orders:read"])
   def stock(who: Person):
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

## システムユーザーとして、ほかのアプリの API を呼ぶ

夜間の集計など、人がいない処理から呼ぶときに使う。人から来た操作では、上の `who.token_for` を使う。

1. アプリの承認を済ませる（下）。
2. 持ち主が、認証アプリのアプリの画面で、呼ぶ API のスコープを「システムユーザー」として申し込む。許すかは、その API の持ち主が決める。
3. 持ち主が、システムユーザーを作り、2 のスコープを割り当てる。
4. システムユーザーの ID を、環境変数 `AUTH_SYSTEM_USER_ID` に設定する（例：`sysuser-…`）。
5. `requests` の `auth` に渡して呼ぶ。

   ```py
   import requests
   from teppen_flask_auth import ApiAuth

   stock_api = ApiAuth("https://auth.example.com/apis/api-3Fq9LmT2")  # 呼ぶ API の識別子

   with app.app_context():  # 画面や API の関数の中では要らない。Dash では app.server.app_context()
       requests.get("https://stock.example.com/items", auth=stock_api, timeout=10)
   ```

- トークンは期限の前まで使い回す。401 で断られたら、取り直して 1 回だけ送り直す。それでも断られたときと、403 などは、答えをそのまま返す。
- トークンが取れないときは、送らずに例外にする。承認されていなければ `AppNotApprovedException`、断られたら（スコープが割り当てられていないなど）`RefusedByAuthAppException`、ほかは `AuthenticationServerException`（前の 2 つも、この一種）。
- API ごとにシステムユーザーを分けるときは、`ApiAuth(識別子, system_user_id="sysuser-…")` と書く。
- トークンは、書いた URL の相手に渡る。識別子と違うアプリの URL を書かない。`requests.Session` の `auth` に入れるなら、その API だけを呼ぶ Session にする。

## ほかのアプリに API を提供する

認証アプリに登録したほかのアプリが、認証アプリのトークンで呼ぶ API を作る。サインインの設定をしていないアプリでも使える。

1. 持ち主が、認証アプリの画面で API とスコープを登録する。
2. 環境変数 `AUTH_ISSUER_URL`（認証アプリの公開 URL）と `AUTH_API_IDENTIFIER`（登録した API の識別子）を設定する。
3. `authorize` に、必要なスコープを `scopes` で書く（「通す相手を決める」）。

## アプリの承認

ほかのアプリ経由で来た人として、さらに次のアプリの API を呼ぶときと、システムユーザーとしてほかのアプリの API を呼ぶときは、認証アプリの管理者にアプリを承認してもらう。鍵を作ることと、公開鍵を認証アプリに見せることは、このライブラリがする。

1. 環境変数 `AUTH_ISSUER_URL` と `AUTH_APP_ID`（認証アプリが払い出したアプリの ID）を設定する。
2. 鍵の置き場を渡す。

   ```py
   from teppen_flask_auth import add_auth_setup, file_key_store

   add_auth_setup(app, file_key_store("/data/auth/app-key.json"))  # Dash では app.server を渡す
   ```

3. 持ち主が、認証アプリのアプリの画面で「アプリの URL」を入れ、「承認」で申し込む。認証アプリのサーバーが、`<アプリの URL>/auth-setup/jwks.json` から公開鍵を取る。
4. 管理者が承認すると使えるようになる。`<アプリの URL>/auth-setup` に「承認済み」と出る。

- 鍵の置き場は、ファイルのほかに PostgreSQL と AWS Secrets Manager も選べる（下の「鍵の置き場」）。
- どちらの URL も、サインインなしで開ける。出すのは公開してよい情報だけ。
- 鍵を入れ替えるときは、認証アプリの画面で「鍵を入れ替える」を押す。承認されるまでは、いまの鍵を使う。鍵がもれたときは、先に管理者に承認を外してもらう。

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
from teppen_flask_auth import postgres_key_store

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
from teppen_flask_auth import aws_secrets_manager_key_store

key_store = aws_secrets_manager_key_store(boto3.client("secretsmanager"), "myapp/app-key")  # シークレットの名前か ARN
```

- PostgreSQL に置くときの KMS の鍵は、アプリごとに作る（対称キー）。アプリの IAM ロールに、その鍵への `kms:Encrypt` と `kms:Decrypt` を許す。認証アプリの `KMS_KEY_ID` の鍵は使わない。別の KMS の鍵に替えるときは、`app_keys` の行を消して、もう一度承認を申し込む。
- AWS Secrets Manager のシークレットは、値のないまま先に作っておく（ライブラリは作らない）。自動ローテーションは付けない。アプリの IAM ロールに、`secretsmanager:GetSecretValue` と `secretsmanager:PutSecretValue`（カスタマー管理の KMS キーを使うなら、`kms:Decrypt` と `kms:GenerateDataKey` も）を許す。
- ほかの場所に置くなら、`KeyStore(read=…, write=…)` を渡す（`read` は、まだなければ `None` を返す。`write` は、渡された文字列で丸ごと置き換える）。

## 動き

- サインインしていない人が画面を開くと、サインインに移り、終わると同じ画面に戻る。スクリプトからの呼び出しには 401 を返す。
- 入口、答えのステータス、5 分ごとの確認は、[すべてのライブラリに共通の決まり](https://github.com/IT-TEPPEN/auth/tree/main/clients/contract) のとおり。
- 同じホスト名でポートだけが違うアプリとは、Cookie が共有される。アプリごとにホスト名を分ける。

## 開発（メンテナー向け）

```bash
cd clients/flask-auth
pip install -e ../auth-core -e . -r requirements-test.txt
pytest
```

フレームワークを通したテストは、`clients/contract` にある。
