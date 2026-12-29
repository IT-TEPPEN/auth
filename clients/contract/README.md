# サーバーのライブラリの決まり

アプリのサーバーで使うライブラリ（言語とフレームワークごと）は、どれもこの決まりのとおりに動く。画面のライブラリ（react-auth など）は、この決まりだけを頼りにし、サーバーの言語を知らない。

決まりは `test_*.py` が確かめる。フレームワークごとの見本のアプリ（`samples/`）を、本物の認証アプリにつなぎ、HTTP だけで試す。

## 入口

`<アプリの URL>` のすぐ下に置く。認証アプリには、サインインの戻り先として `/auth/callback`、サインアウトの戻り先として `/` を登録する。

| 入口 | すること |
| --- | --- |
| `GET /auth/sign-in?return_to=<パス>` | 認証アプリへ移す。終わったら `return_to` に戻す。アプリの外を指す `return_to` は `/` とみなす |
| `GET /auth/callback` | 認証アプリから戻ってくるところ。サインインできなければ、わけとやり直しのリンクを 400 の画面で出す |
| `GET /auth/me` | サインインしている人を JSON で返す |
| `POST /auth/sign-out` | アプリからサインアウトし、`{"next_url": …}` を返す。画面がこの URL に移ると、認証アプリからもサインアウトして `/` に戻る |

`GET /auth/me` の項目は `id`・`email`・`name`・`last_name`・`first_name`・`employee_num`・`phs_number`・`organizations`（`id`・`name`・`full_name` の一覧）。`id` のほかは `null` がありうる。

## 答え

アプリの API と `/auth/me`・`/auth/sign-out` に当てはまる。

| ステータス | いつ |
| --- | --- |
| 401 | サインインしていない（切れた、認証アプリでサインアウトした、無効になった） |
| 403 | GET・HEAD・OPTIONS 以外で、`Origin` ヘッダーがアプリの URL のものでない |
| 503 | 認証アプリに確かめられない。サインインは消さない |

## サーバーが画面を作るフレームワーク

Flask・Dash・Hono・Express・Nest.js・Gin など。ブラウザが答えをそのまま画面に出す呼び出し（`Accept` ヘッダーに `text/html` がある）では、次のようにする。

- 画面を開く GET で、サインインしていなければ、401 の代わりに `/auth/sign-in` へ移し、終わったら同じ画面に戻す。フォームの送信は 401 のまま。
- `POST /auth/sign-out` は、`next_url` を返す代わりに、そこへ移す（これは、どのフレームワークでも）。

## サインイン状態

- ブラウザには Cookie だけを渡す。JavaScript から読めず、アプリの URL が https なら `Secure` と `__Host-` を付ける。トークンはサーバーだけが持つ。
- リフレッシュトークンは、何が失敗しても 2 回使わない。新しいものを受け取ったら、まず書き込む。待っていたブラウザがいなくなっても、更新は最後まで行う。
- 最長 30 日。5 分ごとに、リフレッシュして userinfo を読み直す。同時に来たリクエストのうち、認証アプリに聞くのは 1 つだけ（ほかのプロセスも含む）。
- 置き場はアプリが用意し、読む・足す・変わっていなければ書き換える・消す、の 4 つをライブラリに渡す。鍵は Cookie の値のハッシュにする。値は JSON で、最後に確かめた時刻を `checked_at`、終わる時刻を `expires_at`（どちらも UNIX 時刻の秒）に持つ。

## サインインした人の代わりに呼ぶ、ほかのアプリの API

アプリは、呼ぶ API の識別子とスコープの一覧をライブラリに渡す。ライブラリは、サインインのときにまとめて頼み、アクセストークンを API ごとのトークンに換えて（認証アプリの ADR-010 の 2.1）、アプリに渡す。

| ステータス | いつ |
| --- | --- |
| 401 | サインインしていない。本人が許可を取り消した |
| 403 | その API を使うことを許されていない |
| 503 | 認証アプリからトークンを取れない。サインインは消さない |

- API ごとのトークンは、プロセスのメモリーだけに、最長 5 分置く。サインインを確かめてアクセストークンが新しくなったら、取り直す。
- サインインのときに頼んだものを、サインイン状態の `asked_for`（スコープと API の識別子を空白で区切ったもの）に持つ。アプリが今要るものがそこになければ、サインインしていないものとして扱う。
- アクセストークンが断られたら、サインインを確かめ直してから、もう一度だけ換える。

## ほかのアプリに提供する API

アプリは、API ごとに、必要なスコープを書く。ライブラリは、`Authorization: Bearer` のトークンを ADR-020 の 3 のとおりに確かめ、だれが呼んだかをアプリに渡す。サインインの Cookie では通さず、トークンではサインインしたことにしない。

| ステータス | いつ | `WWW-Authenticate` |
| --- | --- | --- |
| 401 | トークンがない | `Bearer` |
| 401 | この API のトークンでない、期限が切れた | `Bearer error="invalid_token"` |
| 403 | 必要なスコープが 1 つでも足りない | `Bearer error="insufficient_scope", scope="<必要なスコープ>"` |
| 503 | 認証アプリから、確かめる鍵を取れない | |

- 渡すものは、呼んできたアプリの ID、人の ID かシステムユーザーの ID のどちらか一方、スコープ、トークンの ID（`jti`）。
- スコープを書いていない API は、だれも通さない。
- 鍵は 1 時間使い回す。知らない鍵の名前が来ても、取り直すのは 1 分に 1 回まで。

## 呼んできた人の代わりに、さらに呼ぶ API

人の代わりに呼ばれたアプリが、同じ人として次のアプリの API を呼ぶ（例：勤怠 → 経費 → 会計の、経費）。管理者が承認したアプリだけ（認証アプリの ADR-010 の 2.1）。今は FastAPI・Flask・Dash のライブラリだけにある。Node.js と Go には、認証アプリの `docs/roadmap.md` の C2-2 で足す。

アプリは、鍵の置き場をライブラリに渡す。ライブラリは、鍵を作り、`GET /auth-setup`（承認されたかの画面）と `GET /auth-setup/jwks.json`（公開鍵）を、サインインなしで開けるようにする。次のアプリ宛てのトークンは、受け取ったトークンとスコープを確かめてから、承認された鍵で署名して取る。

| ステータス | いつ |
| --- | --- |
| 401（`Bearer error="invalid_token"`） | 受け取ったトークンを換えられない（本人がサインアウトした、許可を取り消した、途中のアプリが止められた） |
| 403 | 人の代わりの呼び出しでない。次の API の、アプリが書いたスコープを 1 つでも許されていない |
| 503 | アプリが承認されていない。認証アプリからトークンを取れない |

- トークンは、受け取ったトークンごとに、プロセスのメモリーだけに、最長 5 分置く。
- 新しい鍵が承認されたら、アプリを起動し直さなくても、どのプロセスもその鍵を使う。

## 見本のアプリ

`samples/<名前>/start.sh` で動く。次の環境変数を受け取る。

| 環境変数 | 内容 |
| --- | --- |
| `PORT` | 127.0.0.1 で待つポート |
| `SESSION_DB` | サインイン状態を置く SQLite のファイル。表 `app_sessions (key, value, expires_at)` はテストが作る |
| `KEY_FILE` | アプリの鍵を置くファイル |
| `AUTH_ISSUER_URL`・`AUTH_APP_ID`・`AUTH_CLIENT_SECRET`・`AUTH_APP_URL`・`AUTH_API_IDENTIFIER` | ライブラリの設定 |
| `STOCK_API` | 人の代わりに呼ぶ API の識別子。`items:read` と `items:write` を頼む |

決まりの入口のほかに、`GET /stock-token` を持ち、`STOCK_API` を呼ぶトークンを `{"token": …}` で返す（テストのため。ふつうのアプリはブラウザに渡さない）。また、`GET /orders` と `POST /orders` を持ち、サインインしている人の ID を `{"user_id": …}` で返す。`GET /api/orders`（`orders:read` が要る）と `POST /api/orders`（`orders:read` と `orders:write` が要る）は、呼んできた相手を `client_id`・`user_id`・`system_user_id`・`scopes`・`jti` で返す。

## 動かし方

```bash
docker build -t auth:local .   # リポジトリの一番上で
cd clients/contract
pip install -r requirements.txt -e ../auth-core -e ../fastauth -e "../flask-auth[dash]"
playwright install chromium   # Dash だけ
SAMPLE=fastapi pytest         # flask、dash も同じ
(cd .. && npm ci && npm run build) && SAMPLE=hono pytest   # Node.js 24。express、nest も同じ
(cd samples/go && go build -o bin/ ./cmd/...) && SAMPLE=gin pytest   # nethttp、echo も同じ
```
