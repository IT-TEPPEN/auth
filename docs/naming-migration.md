# 名前の移り方（ADR-007「名前の付け方」）

ADR-007 の「名前の付け方」に合わせて、今の名前をどう変えるかの一覧。コンテキストごとの PR で変え、変え終わった行は消す。すべて終わったら、このファイルを消す。動きは変えない（名前だけ）。

**要相談** と書いた行は、`Port` などを付けるだけでは役割が分からないため、名前そのものを変える案。

## すべてのコンテキストに共通

```
 ユースケースの道具のフィールド   d                      → deps（archtest の監査ログの検査も合わせる）
 ポート                         Transactor             → TransactorPort
                                Locker                 → LockerPort
                                AuditLog               → AuditLogPort
 Deps のフィールド               Tx                     → TransactorPort
                                Locker                 → LockerPort
                                Audit                  → AuditLogPort（archtest の監査ログの検査も合わせる）
 httpapi のハンドラー            svc *app.Service       → service
```

## account

```
 domain   Repository             → AccountRepository
          SignInAttempts         → SignInAttemptRepository
          PasswordTokens         → PasswordTokenRepository
          VerificationCodes      → VerificationCodeRepository
 port     PasswordHasher         → PasswordHasherPort
          Notifier               → NotifierPort
          SessionRevoker         → SessionRevokerPort
          SystemUsers            → ManagedSystemUsersPort（要相談：管理しているシステムユーザーを調べて止める口）
          OrganizationDirectory  → OrganizationDirectoryPort
 Deps     Accounts               → AccountRepository
          Attempts               → SignInAttemptRepository
          PasswordTokens         → PasswordTokenRepository
          Codes                  → VerificationCodeRepository
          Hasher                 → PasswordHasherPort
          Notifier               → NotifierPort
          Organizations          → OrganizationDirectoryPort
          Sessions               → SessionRevokerPort
          SystemUsers            → ManagedSystemUsersPort
 infra    postgres.Accounts          → PostgresAccountRepository
          postgres.SignInAttempts    → PostgresSignInAttemptRepository
          postgres.PasswordTokens    → PostgresPasswordTokenRepository
          postgres.VerificationCodes → PostgresVerificationCodeRepository
          password.Hasher            → Argon2PasswordHasher
          mail.MailNotifier          → MailNotifier（そのまま）
```

## audit

```
 domain   Repository             → AuditEventRepository
 port     UserDirectory          → UserDirectoryPort
 Deps     Events                 → AuditEventRepository
          Users                  → UserDirectoryPort
 infra    postgres.Reader        → PostgresAuditEventRepository
          postgres.Writer        → PostgresAuditLog（AuditLogPort の実装。cmd/server がほかのコンテキストに渡す）
```

## organization

```
 domain   Repository             → OrganizationRepository
 port     NameHistory            → NameHistoryPort
          MemberReader           → MemberReaderPort
 Deps     Organizations          → OrganizationRepository
          History                → NameHistoryPort
          Members                → MemberReaderPort
 infra    postgres.Organizations → PostgresOrganizationRepository
          postgres.Names         → PostgresNameHistory
```

## session

```
 domain   Repository                 → RefreshSessionRepository
          TemporaryTokenRepository   → そのまま
          SigningKeyRepository       → そのまま
 port     TokenCodec                 → LegacyTokenCodecPort（要相談：旧形式のトークン。ADR-020）
          KeySet                     → LegacyJWKSPort（要相談：旧形式の JWKS を返す口）
          StandardAccessTokens       → StandardAccessTokenCodecPort（要相談）
          SigningKeyPairs            → SigningKeyPairPort（要相談：秘密鍵を作る・捨てる口）
          SubjectReader              → SubjectReaderPort
          SessionListing             → SessionListingPort
          SystemUserDirectory        → SystemUserDirectoryPort
 Deps     Sessions                   → RefreshSessionRepository
          Subjects                   → SubjectReaderPort
          AccessTokens               → AccessTokenCodecPort
          RefreshTokens              → RefreshTokenCodecPort
          AccessKeys                 → LegacyJWKSPort
          Applications               → ApplicationAllowlist（道具ではなく設定の値。型の名前に合わせる）
          Listings                   → SessionListingPort
          SystemUsers                → SystemUserDirectoryPort
          TemporaryTokens            → TemporaryTokenRepository
          SigningKeyPairs            → SigningKeyPairPort
 infra    postgres.Sessions          → PostgresRefreshSessionRepository
          postgres.TemporaryTokens   → PostgresTemporaryTokenRepository
          signingkey.Keys            → PostgresSigningKeyRepository
          signingkey.Pairs           → EnvelopeSigningKeyPairs（KMS で暗号化して DB に置く）
          token.Manager              → LegacyJWTCodec
          token.Keys                 → LegacyKeyStore（要相談：旧形式の鍵を DB に置き、JWKS も返す）
          token.StandardAccessTokens → StandardAccessTokenJWTCodec
```

## site

```
 domain   Repository             → SiteRepository
 port     PageReader             → PageReaderPort
 Deps     Sites                  → SiteRepository
          Pages                  → PageReaderPort
 infra    postgres.Sites         → PostgresSiteRepository
          ogp.Reader             → OGPPageReader
```

## systemuser

```
 domain   Repository             → SystemUserRepository
 port     Accounts               → AccountStatusPort（要相談：アカウントが止まっていないかを調べる口）
 Deps     SystemUsers            → SystemUserRepository
          Accounts               → AccountStatusPort
 infra    postgres.SystemUsers   → PostgresSystemUserRepository
```

## 進め方

1. この文書（ルールと一覧）を決める。
2. （済み）archtest に入れる（`internal/archtest/naming_test.go`）：`...Deps` のフィールド名が型の名前と同じこと、ユースケースの道具のフィールドが `deps` であること、リポジトリの名前が `Repository` で終わること、ポートの名前が `Port` で終わること。まだ移っていないものは `namingPending` に入れてあり、移るたびに消す（消し忘れるとテストが落ちる）。
3. コンテキストごとに名前を変える（1 つの PR に 1 つのコンテキスト）。小さいものから：site → systemuser → organization → audit → account → session。
