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
| HOST_RESOURCE_APP | リソースアプリのホスト名                                | 必須         | -            | resource-app.test.com        |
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

## アプリの承認

認証アプリの API をアプリとして呼ぶには、認証アプリの管理者にアプリを承認してもらう（0.4.0 から。認証アプリは 1.4.0 の次の版から）。鍵を作ること・公開鍵を渡すこと・結果を受け取ることは、このライブラリがする。

1. 認証アプリの画面でアプリを作り、アプリの ID を環境変数に設定する。

   | 環境変数名 | 説明 | 例 |
   | --- | --- | --- |
   | AUTH_APP_ID | 認証アプリが払い出したアプリの ID | app-7Kq2mXw9 |
   | AUTH_ISSUER_URL | 認証アプリの公開 URL（認証アプリの `ISSUER_URL` と同じ値） | https://auth.example.com |

   両方を設定するか、どちらも設定しない（片方だけなら起動しない）。通信の宛先は、今までどおり `JWKS_ENDPOINT` のホスト。

2. 承認の画面を足す。

   ```py
   from fastauth import auth_setup_router

   app.include_router(auth_setup_router())
   ```

3. アプリの持ち主が `/auth-setup` を開いて「承認を申し込む」を押し、移った先の認証アプリの画面で、リポジトリの URL を入れて申し込む。管理者が承認すると、鍵が使えるようになる。

`/auth-setup` には、サインインは要らない。誰が申し込んだかは認証アプリが確かめ、登録されるのは、いつもこのアプリが作った鍵だけのため。

### 鍵の置き場

秘密の鍵は、既定では、起動したディレクトリの `.fastauth/app-key.json` に置く。**コンテナを作り直すと消える場所や、サーバーごとに別の場所に置くと、承認をやり直すことになる。** 残る場所を選ぶか、DB などに読み書きする関数を渡す。

```py
from fastauth import KeyStore, auth_setup_router, file_key_store

auth_setup_router(key_store=file_key_store("/data/auth/app-key.json"))

# read は、まだなければ None を返す。write は、渡された文字列で丸ごと置き換える
auth_setup_router(key_store=KeyStore(read=read_from_db, write=write_to_db))
```

## 対応する Python と認証アプリの版

| fastauth | Python | 認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)） |
| --- | --- | --- |
| 0.3.x | 3.10 以上 | 1.x |
| 0.2.x | 3.10 以上 | 1.x（`AuthClientV2` は 1.4.0 まで） |

- 認証アプリの API の認証を必須にする（`API_AUTH_REQUIRED=true`。認証アプリの `docs/roadmap.md` の A6）と、`get_user`・`get_users`・`get_organization`・`get_organizations` は使えなくなる。それまでに、トークンを付けて呼ぶ版を出す。

## 0.4.0 での変更点（未公開）

- アプリの承認の画面（`auth_setup_router`）と、環境変数 `AUTH_APP_ID`・`AUTH_ISSUER_URL` を足した。設定しなければ、動きは変わらない

## 0.3.0 での変更点

- `AuthClientV2` をなくした。認証アプリが、アクセスキーでトークンを出す古いシステムユーザーの機能（`/api/v2/tokens`）を 1.4.0 の次の版でなくすため

## 0.2.3 での変更点

- 置き場所を IT-TEPPEN/authentication の `libs/fastauth` から、IT-TEPPEN/auth の `clients/fastauth` に移した。使い方とコードは変わらない
- 対応する Python を 3.10 以上と明記した（パッケージの情報に `requires-python` を入れた）

## 開発（メンテナー向け）

```bash
cd clients/fastauth
pip install -e . -r requirements-test.txt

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

