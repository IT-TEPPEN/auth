# バックエンドのコンテキスト

層と依存の決まりは ADR-007。`internal/archtest` が確かめる。

## コンテキストと責務

| コンテキスト | 責務 |
| --- | --- |
| account | アカウント：サインアップ・サインイン・ロック・メールアドレスの検証・パスワード・ユーザー情報・管理者権限・無効化と削除・組織への割り当て |
| session | サインインの状態と OIDC（ADR-027）：トークンの発行・確認・リフレッシュ・サインアウト、署名の鍵、JWKS。誰に何を許すかは持たない |
| organization | 組織の木（ADR-009） |
| site | 連携サイトと OGP |
| systemuser | システムユーザーと、その管理者・スコープの割り当て（ADR-013・ADR-026 の 8） |
| client | アプリと持ち主・承認・SSO の設定、API のスコープを使う許可、人の同意（ADR-026）、トークンの受け手の API の登録（ADR-010 の 1.3・ADR-025） |
| group | グループと、その管理者・メンバー・システムユーザー（ADR-022）。秘密は持たない |
| vault | 秘密の項目と、その暗号化・共有・取り出し（ADR-016）。誰がどのグループかは持たない |
| audit | 監査ログの書き込みと閲覧（ADR-012） |

## コンテキストのつながり

コンテキストは互いを import しない。使う側の `app` がポートを持ち、`cmd/server` がほかのコンテキストのユースケースでそれを満たす。

| 使う側 | 使われる側 | 何のため |
| --- | --- | --- |
| account | organization | 組織があるか、組織の名前 |
| account | session | 無効化・削除のとき、サインインを終わらせる |
| account | systemuser・group・client | 無効化・削除のとき、その人だけが管理しているものを調べ、その人を外す（ADR-013・022・026） |
| account | vault | 強制で無効化・削除したとき、管理者のいなくなったグループの秘密を止める（ADR-016 の 4） |
| session | account・organization | トークンの持ち主の情報と、無効になっていないか |
| session | client | アプリの SSO の設定・同意・署名の確認、止められていないか、宛先の API |
| session | systemuser | システムユーザーが有効か、使えるスコープ |
| organization | account | 組織のメンバー |
| systemuser | account | 管理者にする人や、残る管理者が有効か |
| systemuser | client | アプリの名前と持ち主、割り当てられるスコープ |
| client | account | 持ち主にする人や、残る持ち主が有効か |
| client | session | アプリを止めたとき、リフレッシュトークンを止める |
| group | account | メンバーにする人や、残る管理者が有効か |
| group | systemuser | システムユーザーの管理者 |
| group | vault | グループを消すとき、秘密が残っているか |
| vault | group | 呼び出し元がどのグループの何か |
| audit | account | ユーザーの名前 |

site は、どのコンテキストも使わない。監査ログは、すべてのコンテキストが audit に書く。
