# ADR-001: API Versioning Strategy

## Status
Accepted（OIDC のエンドポイントのパスは ADR-010、認証アプリ自身の API のパスは ADR-018、互換性の方針は ADR-017 で置き換え）

## Context
OIDC認証アプリケーションのAPIエンドポイントにおいて、将来的な機能追加や仕様変更に対応するため、バージョニング戦略を決定する必要がある。

## Decision
APIパスにバージョン番号を含める戦略を採用する。

### バージョニング規則
- **パス形式**: `/v{MAJOR}/endpoint`
- **例**: `/v1/auth`, `/v1/token`, `/v1/userinfo`

### 互換性ポリシー
1. **同一バージョン内での変更**
   - 後方互換性を維持する
   - 新しいオプションパラメータの追加は可能
   - 既存パラメータの削除・必須化は禁止
   - レスポンス形式への新フィールド追加は可能

2. **メジャーバージョンアップ時**
   - 後方互換性は不要
   - 破壊的変更（Breaking Changes）を許可
   - 既存APIの削除・変更が可能
   - クライアントは新バージョンへの移行が必要

### バージョン管理対象エンドポイント
- Authorization Endpoint: `/v1/auth`
- Token Endpoint: `/v1/token`
- UserInfo Endpoint: `/v1/userinfo`
- Logout Endpoint: `/v1/logout`

### 標準仕様エンドポイント（バージョニング対象外）
以下のエンドポイントはOIDC標準仕様で定められているため、バージョニングしない：
- Discovery Endpoint: `/.well-known/openid-configuration`
- JWKS Endpoint: `/.well-known/jwks.json`

## Consequences
### Positive
- APIの進化に対する明確な指針
- クライアント側での互換性管理が容易
- 段階的な機能追加・改善が可能

### Negative
- 初期実装時からバージョニングのオーバーヘッド
- 複数バージョンの同時サポートが必要になる可能性

## Implementation Notes
- 初回リリースはv1として開始
- バージョン番号はメジャーバージョンのみ使用
- APIドキュメントには常にバージョン情報を明記