# ADR-028: ユーザーの属性とクレーム（ID トークン・userinfo）

## Status
Accepted

## Context

- 標準形式のアクセストークンには、属性を入れない（ADR-020 の 3）。属性は ID トークンと userinfo で返す。
- 返したクレームの意味をあとで変えると、メジャー版になる（ADR-017）。項目を足すだけならマイナー。

## Decision

### 1. ID トークンと userinfo の分担

| | 入れるもの |
| --- | --- |
| ID トークン | サインインした人が誰か：`sub`・`auth_time`・`amr`・`nonce`、スコープに応じて `name`・`family_name`・`given_name`（`profile`）、`email`・`email_verified`（`email`） |
| userinfo | 下の 2 の表のすべて。聞かれるたびに今の値を返す |

- 社内の属性（社員番号・PHS 番号・組織）は、userinfo だけで返す。ID トークンは出した時点の値で、サインイン（最長 30 日。ADR-027 の 2）の間に古くなるため。

### 2. userinfo のクレーム

| スコープ | クレーム |
| --- | --- |
| `openid` | `sub` |
| `profile` | `name`（姓と名を空白でつなぐ）・`family_name`・`given_name`・`employee_num`・`phs_number` |
| `email` | `email`・`email_verified` |
| `own-organization:read` | `organizations`：`[{ "id": 数値, "name": 文字列, "full_name": 文字列 }]` |

- 独自のクレームの名前と値の形は、旧形式と同じにする（`employee_num`・`phs_number`・組織の `id`・`name`・`full_name`）。アプリが旧形式から移りやすくするため。
- `organizations` は、最初から配列にする。今は 1 人 1 組織なので、0 件か 1 件。兼務を扱うときも件数が増えるだけで、意味は変わらない。主務かどうかが要るようになったら、要素に項目を足す。
- 値のないクレームは入れない（プロフィールを登録していない人の `profile` の項目、PHS 番号のない人の `phs_number`）。組織のない人の `organizations` は `[]`。

### 3. 返さないもの

- **認証アプリの管理者かどうか**（旧形式の `is_admin`）：返さない。これは認証アプリを管理する権限で、ほかのアプリの権限ではない。アプリの管理者は、各アプリが決める。
- **役割（`role`）**：持たせない。人の権限は各アプリが決める（ADR-011）。

## Consequences

### Positive

- 兼務を扱っても、クレームの意味が変わらない。
- アプリは、権限の判断に古い属性を使わずに済む。
- 認証アプリの管理者の権限が、ほかのアプリに広がらない。

### Negative

- 社内の属性が要るアプリは、サインインのあとに userinfo を呼ぶ。
- 組織が 1 件しかない間も、アプリは配列として読む。
- 旧形式で `is_admin` を使って自分の管理者を決めているアプリは、新しい形式に移るときに、管理者を自分で持つ。
- `profile` を頼んだアプリには、氏名だけが欲しくても社員番号と PHS 番号が渡る（同意画面に書く）。
