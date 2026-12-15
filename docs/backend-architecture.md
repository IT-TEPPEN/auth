# バックエンドのコンテキスト

層と依存の決まりは ADR-007。`internal/archtest` が確かめる。

## コンテキストと責務

| コンテキスト | 責務 |
| --- | --- |
| account | アカウント：サインアップ・サインイン・ロック・メールアドレスの検証・パスワード・ユーザー情報・管理者権限・無効化と削除・組織への割り当て |
| session | サインインの状態：トークンの発行・確認・リフレッシュ・サインアウト、署名の鍵、JWKS |
| organization | 組織の木（ADR-009） |
| site | 連携サイトと OGP |
| systemuser | システムユーザーとアクセスキー（ADR-013） |
| client | アプリと持ち主（ADR-026 の 1）、トークンの受け手の API の登録（ADR-010 の 1.3・ADR-025）。SSO の設定もここに足す（ADR-026） |
| group | グループと、その管理者・メンバー・システムユーザー（ADR-022）。アカウントが有効かは account に、システムユーザーの管理者は systemuser に聞く。秘密は持たない |
| vault | 秘密の項目と、その暗号化（ADR-016）。グループは group に聞く |
| audit | 監査ログの書き込みと閲覧（ADR-012） |

## コンテキストのつながり

コンテキストは互いを import しない。使う側の `app` がポートを持ち、`cmd/server` がほかのコンテキストのユースケースでそれを満たす。

```
session ──(トークンの持ち主)────────→ account, organization
session ──(システムユーザーとアクセスキー)→ systemuser
account ──(組織があるか・組織名)────→ organization
account ──(セッションを取り消す)─────→ session
account ──(管理しているシステムユーザー)→ systemuser   ユーザーの無効化と削除（ADR-013）
organization ──(組織のメンバー)─────→ account
systemuser ──(アカウントが有効か)───→ account
audit ──(ユーザーの名前)───────────→ account
全部 ──(監査ログを書く)──────────→ audit
```
