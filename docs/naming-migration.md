# 名前の移り方（ADR-007「名前の付け方」）

ADR-007 の「名前の付け方」に合わせて、今の名前をどう変えるかの一覧。コンテキストごとの PR で変え、変え終わった行は消す。すべて終わったら、このファイルを消す。動きは変えない（名前だけ）。

## session

```
 domain   TemporaryTokenRepository   → そのまま
          SigningKeyRepository       → そのまま
 infra    postgres.TemporaryTokens   → PostgresTemporaryTokenRepository
          token.Manager              → LegacyJWTCodec
          token.Keys                 → LegacyKeyStore（旧形式の鍵を DB に置き、JWKS も返す）
          token.StandardAccessTokens → StandardAccessTokenJWTCodec
```

## 進め方

1. この文書（ルールと一覧）を決める。
2. （済み）archtest に入れる（`internal/archtest/naming_test.go`）：`...Deps` のフィールド名が型の名前と同じこと、ユースケースの道具のフィールドが `deps` であること、リポジトリの名前が `Repository` で終わること、ポートの名前が `Port` で終わること。まだ移っていないものは `namingPending` に入れてあり、移るたびに消す（消し忘れるとテストが落ちる）。
3. コンテキストごとに名前を変える（1 つの PR に 1 つのコンテキスト）。小さいものから：site（済み）→ systemuser（済み）→ organization（済み）→ account（済み）→ audit（済み）→ session。
