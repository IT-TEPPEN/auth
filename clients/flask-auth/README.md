# teppen-flask-auth

Flask と Dash のアプリに、認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)）のシングルサインオンでサインインする。認証アプリの `OIDC_ENABLED=true` のときに使える。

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
from teppen_flask_auth import add_sign_in, get_signed_in_user, require_sign_in

from app.sessions import session_store

app = Flask(__name__)
add_sign_in(app, session_store)
app.before_request(require_sign_in)  # アプリ全体で、サインインを求める

@app.get("/")
def top():
    return f"{get_signed_in_user().name} さん"
```

一部だけで求めるときは、`app.before_request` の代わりに、Blueprint の `before_request` に `require_sign_in` を渡すか、関数の中で `get_signed_in_user()` を呼ぶ。

### Dash

```py
from dash import Dash, Input, Output, html
from teppen_flask_auth import get_signed_in_user
from teppen_flask_auth.dash import add_sign_in_to_dash

from app.sessions import session_store

app = Dash(__name__)
add_sign_in_to_dash(app, session_store)  # アプリ全体で、サインインを求める
app.layout = html.P(id="user")

@app.callback(Output("user", "children"), Input("user", "id"))
def show_user(_):
    return f"{get_signed_in_user().name} さん"
```

- `get_signed_in_user()` は、コールバックの中で使う。レイアウトの関数では使えない（Dash は、起動や準備のときにも呼ぶため）。
- 画面を開いたままサインインが切れたら、次の操作でサインインに移り、同じ画面に戻る。その操作はやり直しになる。
- Flask で動く Dash だけに対応している（FastAPI や Quart で動かす Dash は使えない）。

### サインアウト

`/auth/sign-out` に POST するフォームを置く。認証アプリからもサインアウトして、アプリのトップに戻る。

```html
<form method="post" action="/auth/sign-out"><button>サインアウト</button></form>
```

Dash では `html.Form(html.Button("サインアウト"), action="/auth/sign-out", method="post")`。

## サインインした人の代わりに、ほかのアプリの API を呼ぶ

1. 持ち主が、認証アプリのアプリの画面で、呼ぶ API のスコープを「人の代わり」で申し込む。許すかは、その API の持ち主が決める。
2. 呼ぶ API の識別子と、そこで使うスコープを書き、`add_sign_in`（Dash は `add_sign_in_to_dash`）に渡す。

   ```py
   from teppen_flask_auth import OtherApi, add_sign_in, get_api_token

   STOCK = OtherApi("https://auth.example.com/apis/api-3Fq9LmT2", "items:read")
   add_sign_in(app, session_store, [STOCK])
   ```

3. 画面や API の関数（Dash はコールバック）の中で、トークンを受け取って呼ぶ。

   ```py
   @app.get("/stock")
   def stock():
       headers = {"Authorization": f"Bearer {get_api_token(STOCK)}"}
       return requests.get("https://stock.example.com/api/items", headers=headers, timeout=10).json()
   ```

- サインインのときに、書いた API すべての同意をまとめて求める。API かスコープを書き足すと、サインイン済みの人も、次の操作でサインインに移る（認証アプリにサインイン済みなら、必要なときに同意画面だけが出る）。
- トークンは 5 分まで使い回し、ライブラリが取り直す。アプリで保管しない。ブラウザにも渡さない。
- サインインしていないときの扱いは、ほかの画面や API と同じ。使うことを許されていない API では 403、認証アプリにつながらないときは 503 を返す。
- サインインしたあとに API の持ち主が許したときは、その人がサインインし直すと使えるようになる。
- 許されたスコープだけが渡る。足りないと、呼んだ API が 403 を返す。
- トークンは、送った相手がそのまま使える。識別子と違うアプリの URL に送らない。

## ほかのアプリに API を提供する

認証アプリに登録したほかのアプリが、認証アプリのトークンで呼ぶ API を作る。サインインの設定をしていないアプリでも使える。

1. 持ち主が、認証アプリの画面で API とスコープを登録する。
2. 環境変数 `AUTH_ISSUER_URL`（認証アプリの公開 URL）と `AUTH_API_IDENTIFIER`（登録した API の識別子）を設定する。
3. 必要なスコープを書く。

   ```py
   from teppen_flask_auth import get_caller, require_scopes

   @app.get("/api/orders")
   @require_scopes("orders:read")
   def orders():
       caller = get_caller()
       ...
   ```

   Dash では、`@app.server.get("/api/orders")` のように、Dash の中の Flask に作る。

- `caller` の項目は `client_id`（呼んできたアプリの ID）・`user_id`（人の代わりに呼んだとき）・`system_user_id`（システムユーザーとして呼んだとき）・`scopes`・`jti`。
- どのデータを見せてよいかは、このライブラリは確かめない。`caller` を見て、アプリが決める。
- `app.before_request(require_sign_in)` でアプリ全体にサインインを求めていても、`require_scopes` を付けた API は、トークンだけで確かめる。

## アプリの承認

呼んできた人の代わりに、さらにほかのアプリを呼ぶ（下）には、認証アプリの管理者にアプリを承認してもらう。鍵を作ることと、公開鍵を認証アプリに見せることは、このライブラリがする。

1. 環境変数 `AUTH_ISSUER_URL` と `AUTH_APP_ID`（認証アプリが払い出したアプリの ID）を設定する。
2. 鍵の置き場を渡す。

   ```py
   from teppen_flask_auth import add_auth_setup, file_key_store

   add_auth_setup(app, file_key_store("/data/auth/app-key.json"))  # Dash では app.server を渡す
   ```

3. 持ち主が、認証アプリのアプリの画面で「アプリの URL」を入れ、「承認」で申し込む。認証アプリのサーバーが、`<アプリの URL>/auth-setup/jwks.json` から公開鍵を取る。
4. 管理者が承認すると使えるようになる。`<アプリの URL>/auth-setup` に「承認済み」と出る。

- **鍵の置き場は、コンテナを作り直しても消えず、アプリのすべてのサーバーが同じものを読み書きする場所にする。** 秘密の鍵が入る。DB などに置くなら、`KeyStore(read=…, write=…)` を渡す（`read` は、まだなければ `None` を返す。`write` は、渡された文字列で丸ごと置き換える）。
- どちらの URL も、サインインなしで開ける。出すのは公開してよい情報だけ。
- 鍵を入れ替えるときは、認証アプリの画面で「鍵を入れ替える」を押す。承認されるまでは、いまの鍵を使う。鍵がもれたときは、先に管理者に承認を外してもらう。

## 呼んできた人の代わりに、さらにほかのアプリの API を呼ぶ

勤怠が山田さんの代わりに経費を呼び、経費が同じ山田さんとして会計を呼ぶ、というときの経費の側。

1. 「アプリの承認」と「ほかのアプリに API を提供する」を済ませる。
2. 持ち主が、認証アプリのアプリの画面で、次の API のスコープを「人の代わり」で申し込む。許すかは、その API の持ち主が決める。
3. `require_scopes` を付けた関数の中で、次の API 宛てのトークンを受け取る。

   ```py
   import requests
   from teppen_flask_auth import OtherApi, get_api_token_for_caller, require_scopes

   ACCOUNTING = OtherApi("https://auth.example.com/apis/api-3Fq9LmT2", "entries:read")  # 識別子と、要るスコープ

   @app.get("/api/orders")
   @require_scopes("orders:read")
   def orders():
       headers = {"Authorization": f"Bearer {get_api_token_for_caller(ACCOUNTING)}"}
       return requests.get("https://accounting.example.com/entries", headers=headers, timeout=10).json()
   ```

- 使えるのは、人の代わりに呼ばれたときだけ。システムユーザーとして呼ばれると 403 を返す。
- 次の API のスコープは、持ち主に「人の代わり」で許してもらう。書いたスコープを 1 つでも許されていなければ、403 を返す。本人の同意画面は出ない。
- 本人がサインアウトするか許可を取り消すと、401 を返す。承認が済んでいないときと、認証アプリにつながらないときは 503 を返し、わけをログに出す。
- トークンは 5 分まで使い回し、ライブラリが取り直す。識別子と違うアプリの URL に送らない。

## 動き

- サインインしていない人が画面を開くと、サインインに移り、終わると同じ画面に戻る。スクリプトからの呼び出しには 401 を返す。
- 入口、答えのステータス、5 分ごとの確認は、[すべてのライブラリに共通の決まり](https://github.com/IT-TEPPEN/auth/tree/main/clients/contract) のとおり。
- `get_signed_in_user()` が返す `SignedInUser` は `id`・`email`・`name`・`last_name`・`first_name`・`employee_num`・`phs_number`・`organizations`（`id`・`name`・`full_name` の一覧）。`id` のほかは `None` がありうる。`organizations` は、持ち主が認証アプリの画面で `own-organization:read` を「人の代わり」として申し込むまで `None`。
- 同じホスト名でポートだけが違うアプリとは、Cookie が共有される。アプリごとにホスト名を分ける。

## 開発（メンテナー向け）

```bash
cd clients/flask-auth
pip install -e ../auth-core -e . -r requirements-test.txt
pytest
```

フレームワークを通したテストは、`clients/contract` にある。
