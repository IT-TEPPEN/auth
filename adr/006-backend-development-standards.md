# ADR-006: バックエンドの開発の進め方（DDD と TDD）

## Status
Accepted（パッケージの構成とドメインモデルの作り方は [ADR-007](./007-backend-package-structure.md)、エラーの扱いは [ADR-008](./008-error-handling.md)、コードとコメントの書き方は `CLAUDE.md`）

## Context
認証の決まりは、間違えると被害が大きい。決まりがどこにあるかが分かり、変えたときに壊れたことにすぐ気付けるようにしたい。

## Decision

- **Domain-Driven Design（DDD）**：業務の決まりを domain に集め、外部の仕組み（HTTP・DB）から離す。DDD の型どおりにすることより、Go の慣例と単純さを優先する。
- **Test-Driven Development（TDD）**：先に失敗するテストを書き、通す最小のコードを書き、整える。
- **道具はコンストラクタで渡す**：使う側がインターフェースを持ち、組み立て（`cmd/server`）で実装を渡す。

## Consequences

- 決まりを、DB や HTTP なしでテストできる。
- 小さな機能でも、層を分ける手間がかかる。
