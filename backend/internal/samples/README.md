# Sample Implementation for DDD & TDD

## ⚠️ 重要な注意事項 / Important Notice

このディレクトリ内のすべてのコードは **サンプル実装** であり、実際のプロダクション環境では使用しないでください。
これらのファイルは、DDD（Domain-Driven Design）とTDD（Test-Driven Development）の開発標準を示すための例として作成されています。

All code in this directory is **sample implementation** and should not be used in production environments.
These files are created as examples to demonstrate DDD (Domain-Driven Design) and TDD (Test-Driven Development) development standards.

## 🚫 プロダクション準備時の作業 / Production Preparation Tasks

プロダクション環境の準備時には、このディレクトリ全体を削除してください：

When preparing for production, delete this entire directory:

```bash
rm -rf internal/samples/
```

## 📁 ディレクトリ構造 / Directory Structure

```
internal/samples/
├── README.md                           # このファイル / This file
├── domain/                            # ドメイン層のサンプル / Domain layer samples
│   ├── entities/                      # エンティティ / Entities
│   │   ├── user.go                    # ユーザーエンティティ / User entity
│   │   └── user_test.go               # ユーザーエンティティのテスト / User entity tests
│   ├── repositories/                  # リポジトリインターフェース / Repository interfaces
│   │   └── user_repository.go         # ユーザーリポジトリ / User repository interface
│   └── services/                      # ドメインサービス / Domain services
│       ├── user_service.go            # ユーザーサービス / User service
│       └── user_service_test.go       # ユーザーサービステスト / User service tests
├── application/                       # アプリケーション層のサンプル / Application layer samples
│   └── usecases/                      # ユースケース / Use cases
│       ├── register_user_usecase.go   # ユーザー登録ユースケース / User registration use case
│       └── register_user_usecase_test.go # ユースケーステスト / Use case tests
├── infrastructure/                    # インフラストラクチャ層のサンプル / Infrastructure layer samples
│   └── repositories/                  # リポジトリ実装 / Repository implementations
│       ├── user_repository_impl.go    # インメモリリポジトリ実装 / In-memory repository impl
│       └── user_repository_impl_test.go # リポジトリテスト / Repository tests
└── interfaces/                       # インターフェース層のサンプル / Interface layer samples
    └── handlers/                      # HTTPハンドラー / HTTP handlers
        └── user_handler.go            # ユーザーハンドラー / User handler
```

## 🎯 学習目標 / Learning Objectives

### DDD (Domain-Driven Design) の実践例 / DDD Implementation Examples

1. **ドメインエンティティ** (`domain/entities/user.go`)
   - ビジネスルールの実装
   - エンティティの不変性の保証
   - ドメインロジックの包含

2. **リポジトリパターン** (`domain/repositories/user_repository.go`)
   - インターフェースによる抽象化
   - データアクセスの分離
   - テスタビリティの向上

3. **ドメインサービス** (`domain/services/user_service.go`)
   - 複数エンティティにまたがるビジネスロジック
   - ドメインルールの実装
   - 依存性注入の活用

4. **アプリケーションサービス/ユースケース** (`application/usecases/`)
   - ビジネスフローの管理
   - トランザクション境界の定義
   - DTOパターンの使用

### TDD (Test-Driven Development) の実践例 / TDD Implementation Examples

1. **単体テスト** (すべての `*_test.go` ファイル)
   - Red-Green-Refactor サイクルの実装
   - テスタブルなコード設計
   - モックとスタブの活用

2. **テスト構造**
   - AAA パターン (Arrange-Act-Assert)
   - テーブル駆動テスト
   - エラーケースのテスト

## 🔧 サンプルの実行方法 / How to Run Samples

### テストの実行 / Running Tests

```bash
# すべてのサンプルテストを実行 / Run all sample tests
cd backend && go test ./internal/samples/...

# 詳細な出力で実行 / Run with verbose output
cd backend && go test -v ./internal/samples/...

# カバレッジを確認 / Check coverage
cd backend && go test -cover ./internal/samples/...
```

### HTTPハンドラーのテスト / Testing HTTP Handlers

サンプルのHTTPハンドラーをテストするには、以下のように実際のサーバーに統合してください：

To test the sample HTTP handlers, integrate them into the actual server like this:

```go
// main.go での統合例 / Integration example in main.go
func main() {
    // ... 他の設定 / other setup ...
    
    // サンプルハンドラーの設定（開発環境のみ）
    // Setup sample handlers (development only)
    if os.Getenv("ENVIRONMENT") == "development" {
        userRepo := repositories.NewInMemoryUserRepository()
        userService := services.NewUserService(userRepo)
        registerUseCase := usecases.NewRegisterUserUseCase(userService)
        checkEmailUseCase := usecases.NewCheckEmailAvailabilityUseCase(userService)
        userHandler := handlers.NewUserHandler(registerUseCase, checkEmailUseCase)
        userHandler.SetupRoutes(router)
    }
}
```

## 📚 参考リソース / Reference Resources

- [ADR-006: Backend Development Standards](/adr/006-backend-development-standards.md)
- [Go言語でのDDDパターン](https://golang.org/doc/effective_go.html)
- [Go言語のテストベストプラクティス](https://golang.org/doc/tutorial/add-a-test)

## ❓ 質問・フィードバック / Questions & Feedback

このサンプル実装に関する質問やフィードバックがある場合は、チーム内で議論してください。
これらのサンプルは、実際の開発において参考にすべき標準的なパターンを示しています。

If you have questions or feedback about this sample implementation, please discuss within the team.
These samples demonstrate standard patterns that should be referenced in actual development.