# Frontend Samples - DDD & TDD Implementation Examples

このディレクトリには、フロントエンド開発標準（ADR-007）に従った実装例が含まれています。

## 📁 ディレクトリ構造 / Directory Structure

```
src/
├── components/                     # UIコンポーネント層
│   ├── ui/                        # 基本UIコンポーネント
│   │   └── Button/                # サンプルButtonコンポーネント
│   │       ├── Button.tsx         # コンポーネント実装
│   │       ├── Button.test.tsx    # ユニットテスト
│   │       ├── Button.stories.tsx # Storybookストーリー
│   │       └── index.ts           # エクスポート定義
│   └── samples/                   # このREADME
├── domain/                        # ドメイン層
│   ├── entities/                  # エンティティ（型定義）
│   │   ├── User.ts               # ユーザーエンティティ
│   │   ├── Auth.ts               # 認証エンティティ
│   │   └── index.ts              # エクスポート定義
│   ├── services/                  # ドメインサービス
│   │   ├── authService.ts        # 認証ドメインサービス
│   │   ├── authService.test.ts   # ドメインサービステスト
│   │   └── index.ts              # エクスポート定義
│   └── repositories/              # リポジトリインターフェース
│       ├── AuthRepository.ts     # 認証リポジトリインターフェース
│       └── index.ts              # エクスポート定義
├── infrastructure/                # インフラストラクチャ層
│   ├── api/                      # API通信
│   │   └── client.ts             # APIクライアント
│   └── repositories/             # リポジトリ実装
│       └── AuthRepositoryImpl.ts # 認証リポジトリ実装
├── hooks/                         # カスタムフック
│   ├── useAuth.ts                # 認証フック
│   └── useAuth.test.ts           # 認証フックテスト
└── __tests__/                     # テスト設定
    └── setup.ts                  # テストセットアップファイル
```

## 🎯 学習目標 / Learning Objectives

### Frontend DDD (Domain-Driven Design) の実践例 / Frontend DDD Implementation Examples

1. **エンティティ定義** (`domain/entities/`)
   - TypeScriptインターフェースによるドメインモデルの定義
   - 値オブジェクト（Value Objects）の実装
   - イミュータブルな設計

2. **リポジトリパターン** (`domain/repositories/`)
   - インターフェースによる抽象化
   - データアクセスの分離
   - テスタビリティの向上

3. **ドメインサービス** (`domain/services/`)
   - ビジネスロジックの実装
   - フレームワークに依存しない純粋なTypeScriptコード
   - ドメインルールの検証

4. **インフラストラクチャ層** (`infrastructure/`)
   - 外部システム（API）との連携
   - リポジトリインターフェースの具体実装
   - 技術的関心事の分離

### Frontend TDD (Test-Driven Development) の実践例 / Frontend TDD Implementation Examples

1. **ユニットテスト** (`.test.ts/.test.tsx`)
   - Vitestを使用したテスト実装
   - React Testing Libraryによるコンポーネントテスト
   - ドメインサービスの完全なテストカバレッジ

2. **テスト戦略**
   - Red-Green-Refactorサイクル
   - テストファーストアプローチ
   - モックとスタブの適切な使用

3. **カスタムフックテスト** (`hooks/`)
   - React Testing LibraryのrenderHookの使用
   - 非同期処理のテスト
   - 状態管理のテスト

### Storybook Integration の実践例 / Storybook Integration Examples

1. **コンポーネントカタログ** (`.stories.tsx`)
   - UIコンポーネントの視覚的ドキュメンテーション
   - プロパティの動的変更
   - 使用例の提供

2. **Storybookの設定**
   - Controls addonによるインタラクティブな操作
   - Docs addonによる自動ドキュメント生成
   - デザインシステムとしての活用

## 🛠️ 使用技術 / Technologies Used

- **React 19** - UIフレームワーク
- **TypeScript** - 型安全性
- **Vitest** - テストランナー
- **React Testing Library** - コンポーネントテスト
- **Storybook** - コンポーネントカタログ
- **Tailwind CSS** - スタイリング

## 🚀 実行方法 / How to Run

### テスト実行 / Run Tests
```bash
# 全テスト実行
npm run test

# ウォッチモード
npm run test:watch

# カバレッジ確認
npm run test:coverage
```

### Storybook実行 / Run Storybook
```bash
# Storybook開発サーバー起動
npm run storybook

# Storybookビルド
npm run build-storybook
```

## 📝 実装のポイント / Implementation Points

### DDD設計原則 / DDD Design Principles

1. **ドメイン中心設計** - ビジネスロジックをドメイン層に集約
2. **責任の分離** - 各層の責任を明確に分離
3. **依存関係の制御** - 上位層から下位層への単方向依存

### TDD実践ポイント / TDD Practice Points

1. **テストファースト** - 実装前にテストを書く
2. **小さな単位での実装** - 一度に一つの機能を実装
3. **リファクタリング** - グリーンになった後のコード改善

### React & TypeScript ベストプラクティス / React & TypeScript Best Practices

1. **関数コンポーネント** - クラスコンポーネントは使用しない
2. **TypeScript Strict Mode** - 厳格な型チェック
3. **カスタムフック** - ロジックの再利用とテスタビリティ

## 📚 参考リソース / Reference Resources

- [ADR-007: Frontend Development Standards](/adr/007-frontend-development-standards.md)
- [ADR-003: Frontend Technology Stack](/adr/003-frontend-technology-stack.md)
- [React Testing Library Documentation](https://testing-library.com/docs/react-testing-library/intro/)
- [Storybook Documentation](https://storybook.js.org/docs/react/get-started/introduction)
- [Vitest Documentation](https://vitest.dev/)

## ❓ 質問・フィードバック / Questions & Feedback

このサンプル実装に関する質問やフィードバックがある場合は、チーム内で議論してください。
これらのサンプルは、実際の開発において参考にすべき標準的なパターンを示しています。

If you have questions or feedback about this sample implementation, please discuss within the team.
These samples demonstrate standard patterns that should be referenced in actual development.