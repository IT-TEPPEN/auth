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



## システムユーザーを用いたシステム自体の認証

```python

import os

os.environ["JWKS_ENDPOINT"] = "http://nginx/api/tokens/jwks"
os.environ["HOST_RESOURCE_APP"] = "test"

from fastauth import AuthClientV2

# アクセスキーはコードに書かず、環境変数などから渡す
client = AuthClientV2(access_key=os.environ["AUTH_ACCESS_KEY"])

client.get("http://nginx:81/api/cars/3")

```

## 対応する Python と認証アプリの版

| fastauth | Python | 認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)） |
| --- | --- | --- |
| 0.2.x | 3.10 以上 | 1.x |

- 認証アプリの API の認証を必須にする（`API_AUTH_REQUIRED=true`。認証アプリの `docs/roadmap.md` の A6）と、`get_user`・`get_users`・`get_organization`・`get_organizations` は使えなくなる。それまでに、トークンを付けて呼ぶ版を出す。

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

