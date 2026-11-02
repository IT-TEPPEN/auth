# ADR-006: Backend Development Standards (DDD & TDD)

## Status
Accepted（「ディレクトリ構造」と「レイヤー設計」は [ADR-007](./007-backend-package-structure.md) で置き換え）

## Context
バックエンド開発において、チーム開発の効率性と品質を確保するため、Domain-Driven Design (DDD) とTest-Driven Development (TDD) を基盤とした開発標準を策定する必要がある。これにより、一貫性のあるコード品質とアーキテクチャの維持を実現する。

## Decision
バックエンド開発において以下の開発標準を採用する：

### 1. Domain-Driven Design (DDD) の適用

#### 基本原則
- **Go言語の思想を優先** - DDDの概念を取り入れつつも、Go言語のシンプルさと慣例を優先する
- **ビジネスロジックの中心化** - ドメインロジックをアプリケーションの中心に置く
- **責任の分離** - 各レイヤーの責任を明確に分離する

#### ディレクトリ構造

> この節と次の「レイヤー設計」は [ADR-007](./007-backend-package-structure.md) で置き換えた。
> 層を最上位に置くのではなく、境界づけられたコンテキストを最上位にし、その中で層を分ける。以下は経緯として残す。

```
backend/
├── cmd/                    # エントリポイント
│   └── server/
├── internal/               # 内部パッケージ
│   ├── domain/            # ドメイン層
│   │   ├── entities/      # エンティティ
│   │   ├── repositories/  # リポジトリインターフェース
│   │   └── services/      # ドメインサービス
│   ├── infrastructure/    # インフラストラクチャ層
│   │   ├── database/      # データベース実装
│   │   ├── repositories/  # リポジトリ実装
│   │   └── external/      # 外部API等
│   ├── application/       # アプリケーション層
│   │   ├── usecases/      # ユースケース
│   │   └── dto/           # データ転送オブジェクト
│   └── interfaces/        # インターフェース層
│       ├── handlers/      # HTTPハンドラー
│       ├── middleware/    # ミドルウェア
│       └── validators/    # リクエスト検証
└── pkg/                   # パブリックパッケージ
```

#### レイヤー設計
1. **ドメイン層（Domain Layer）**
   - ビジネスルールとロジックの中心
   - 外部依存を持たない
   - エンティティ、値オブジェクト、ドメインサービスを含む

2. **アプリケーション層（Application Layer）**
   - ユースケースの実装
   - ドメインオブジェクトの調整
   - トランザクション管理

3. **インフラストラクチャ層（Infrastructure Layer）**
   - 外部システムとの連携
   - データベース、外部API、ファイルシステム等

4. **インターフェース層（Interface Layer）**
   - ユーザーインターフェース
   - HTTP API、CLI等

### 2. Test-Driven Development (TDD) の実践

#### TDD サイクル
1. **Red** - 失敗するテストを書く
2. **Green** - テストを通すための最小限のコードを書く
3. **Refactor** - コードを改善する

#### テスト戦略
- **単体テスト（Unit Test）** - 各関数・メソッドの動作を検証
- **統合テスト（Integration Test）** - レイヤー間の連携を検証
- **E2Eテスト（End-to-End Test）** - システム全体の動作を検証

#### テストファイル命名規則
```
- main.go → main_test.go
- user.go → user_test.go
- user_repository.go → user_repository_test.go
```

#### テストディレクトリ構造
```
internal/
├── domain/
│   ├── entities/
│   │   ├── user.go
│   │   └── user_test.go
│   └── services/
│       ├── auth_service.go
│       └── auth_service_test.go
├── application/
│   └── usecases/
│       ├── login_usecase.go
│       └── login_usecase_test.go
└── infrastructure/
    └── repositories/
        ├── user_repository.go
        └── user_repository_test.go
```

### 3. 開発プロセス

#### 機能開発の流れ
1. **ドメインモデリング** - ビジネス要件からドメインエンティティを設計
2. **インターフェース定義** - リポジトリやサービスのインターフェースを定義
3. **TDDでの実装** - テストファースト・アプローチで各レイヤーを実装
4. **統合テスト** - レイヤー間の連携をテスト
5. **リファクタリング** - コードの品質向上

#### コーディング規約
- Go言語の標準的な命名規則に従う
- パッケージ名は小文字の単一語
- インターフェース名は `-er` 接尾辞を使用（例：`UserRepository` → `UserRepositorier`ではなく標準的な`UserRepository`）
- エラーハンドリングはGo言語の慣例に従う

#### コメント
- **コードのコメントは英語で書く。** Go・SQL・スクリプト・Dockerfile・CI などの設定ファイルが対象。ドキュメント（`docs/`・`adr/`・README）は日本語のままでよい。
- **必要なコメントだけを書く。** 名前・型・シグネチャを読めば分かることは書かない。
  - 書かない例: `// Save は Repository の実装`、`// NewX は X を作る`、getter の説明、`// ---- エラー ----` のような見出しの言い換え
  - 書く例: そうしている理由、Python 版との互換のための動き、守るべき決まり（例: `Restore...` を呼んでよい場所）、単位や形式など、コードから読み取れないこと
- 公開している名前すべてにドキュメントコメントを付ける、という golint の決まりは採らない。
- エラーメッセージやテストの失敗メッセージは文字列であり、この決まりの対象外。

### 4. 依存性注入（Dependency Injection）

#### 基本方針
- インターフェースベースの設計
- コンストラクタ注入を優先
- Go言語らしいシンプルな実装

#### 実装例
```go
type UserService struct {
    userRepo UserRepository
}

func NewUserService(userRepo UserRepository) *UserService {
    return &UserService{
        userRepo: userRepo,
    }
}
```

### 5. エラーハンドリング

> この節は [ADR-008](./008-error-handling.md) で置き換えた。

#### 標準的なパターン
- `error` インターフェースの使用
- カスタムエラータイプの定義
- エラーのラッピングとアンラッピング

```go
type DomainError struct {
    Code    string
    Message string
    Err     error
}

func (e *DomainError) Error() string {
    return e.Message
}

func (e *DomainError) Unwrap() error {
    return e.Err
}
```

## Consequences

### Positive
- 一貫性のあるコード構造とアーキテクチャ
- テストカバレッジの向上とバグの早期発見
- ビジネスロジックの明確な分離
- 保守性と拡張性の向上
- Go言語の哲学に沿った実装

### Negative
- 初期学習コストが必要
- 小規模な機能でもある程度の構造化が必要
- 過度な抽象化のリスク

## Implementation Notes

### サンプル実装の提供
- `internal/samples/` ディレクトリにサンプルコードを配置
- 実際のビジネスロジックとは分離して管理
- サンプルコードには明確に「サンプル」である旨を記載
- プロダクション環境では除外する仕組みを整備

### 段階的導入
1. 新機能開発時に標準を適用
2. 既存コードのリファクタリング時に標準に準拠
3. チーム内でのコードレビュー基準として活用

### 継続的改善
- 開発チームのフィードバックに基づく標準の見直し
- Go言語のベストプラクティスの変化に応じた更新
- プロジェクトの成長に合わせた標準の発展

## Compliance
この決定はADR-002 Technology Selection PolicyとADR-004 Backend Technology Stackに準拠している：
- Go言語の選択理由と整合性を保つ
- 安定した開発パターンとツールチェーンの使用
- セキュリティと性能を重視した設計