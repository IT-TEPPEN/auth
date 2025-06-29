# ADR-007: Frontend Development Standards (DDD & TDD)

## Status
Accepted

## Context
フロントエンド開発において、チーム開発の効率性と品質を確保するため、Domain-Driven Design (DDD) とTest-Driven Development (TDD) を基盤とした開発標準を策定する必要がある。バックエンドのADR-006に対応して、フロントエンドでも一貫性のあるコード品質とアーキテクチャの維持を実現する。

React、TypeScript、Tailwind CSSの技術スタック（ADR-003）を基盤として、コンポーネントベースの開発における最適な設計パターンとテスト戦略を定義する。

## Decision
フロントエンド開発において以下の開発標準を採用する：

### 1. Frontend Domain-Driven Design (DDD) の適用

#### 基本原則
- **React思想を優先** - DDDの概念を取り入れつつも、React/TypeScriptのベストプラクティスを優先する
- **コンポーネントの責任分離** - UI、ビジネスロジック、データアクセスを明確に分離する
- **再利用性の向上** - ドメイン層を中心とした設計で、コンポーネントの再利用性を高める

#### ディレクトリ構造
```
frontend/src/
├── components/                 # UIコンポーネント層
│   ├── ui/                    # 基本UIコンポーネント（Button, Input等）
│   │   ├── Button/
│   │   │   ├── Button.tsx
│   │   │   ├── Button.test.tsx
│   │   │   ├── Button.stories.tsx
│   │   │   └── index.ts
│   │   └── Input/
│   ├── features/              # 機能別コンポーネント
│   │   ├── auth/
│   │   │   ├── LoginForm/
│   │   │   ├── SignupForm/
│   │   │   └── index.ts
│   │   └── user/
│   └── layout/               # レイアウトコンポーネント
│       ├── Header/
│       ├── Footer/
│       └── Layout/
├── domain/                    # ドメイン層
│   ├── entities/             # エンティティ（型定義）
│   │   ├── User.ts
│   │   ├── Auth.ts
│   │   └── index.ts
│   ├── services/             # ドメインサービス
│   │   ├── authService.ts
│   │   ├── userService.ts
│   │   └── index.ts
│   └── repositories/         # リポジトリインターフェース
│       ├── AuthRepository.ts
│       ├── UserRepository.ts
│       └── index.ts
├── infrastructure/            # インフラストラクチャ層
│   ├── api/                  # API通信
│   │   ├── client.ts
│   │   ├── endpoints.ts
│   │   └── types.ts
│   ├── repositories/         # リポジトリ実装
│   │   ├── AuthRepositoryImpl.ts
│   │   ├── UserRepositoryImpl.ts
│   │   └── index.ts
│   └── storage/              # ローカルストレージ等
│       ├── localStorage.ts
│       └── sessionStorage.ts
├── hooks/                     # カスタムフック
│   ├── useAuth.ts
│   ├── useUser.ts
│   └── index.ts
├── utils/                     # ユーティリティ
│   ├── validation.ts
│   ├── formatters.ts
│   └── constants.ts
├── types/                     # 共通型定義
│   ├── api.ts
│   ├── common.ts
│   └── index.ts
└── __tests__/                # 統合テスト
    ├── setup.ts
    └── utils.ts
```

#### レイヤー設計
1. **コンポーネント層（Component Layer）**
   - UI表示とユーザーインタラクション
   - プレゼンテーショナルコンポーネントとコンテナコンポーネント
   - Storybookによるカタログ化

2. **ドメイン層（Domain Layer）**
   - ビジネスルールとロジック
   - エンティティ、値オブジェクト、ドメインサービス
   - フレームワークに依存しない純粋なTypeScriptコード

3. **インフラストラクチャ層（Infrastructure Layer）**
   - 外部システムとの連携（API、ローカルストレージ等）
   - リポジトリパターンの実装

4. **フック層（Hook Layer）**
   - ドメインサービスとコンポーネントを繋ぐ
   - 状態管理とビジネスロジックの調整

### 2. Test-Driven Development (TDD) の実践

#### TDD サイクル
1. **Red** - 失敗するテストを書く
2. **Green** - テストを通すための最小限のコードを書く
3. **Refactor** - コードを改善する

#### テスト戦略
- **単体テスト（Unit Test）** - 関数、フック、ドメインサービスの動作を検証
- **コンポーネントテスト（Component Test）** - コンポーネントの表示とインタラクションを検証
- **統合テスト（Integration Test）** - 複数コンポーネント間の連携を検証
- **E2Eテスト（End-to-End Test）** - ユーザーフローを検証

#### テストツール
- **Jest** - テストランナーとアサーション
- **React Testing Library** - コンポーネントテスト
- **@testing-library/jest-dom** - DOM要素のマッチャー
- **@testing-library/user-event** - ユーザーインタラクションのシミュレーション
- **MSW (Mock Service Worker)** - APIモッキング

#### テストファイル命名規則
```
- Button.tsx → Button.test.tsx
- useAuth.ts → useAuth.test.ts
- authService.ts → authService.test.ts
```

#### テストカバレッジ目標
- **ドメインサービス**: 95%以上
- **カスタムフック**: 90%以上
- **UIコンポーネント**: 85%以上

### 3. Storybook による Component Catalog

#### Storybookの役割
- **デザインシステム** - UIコンポーネントのカタログ化
- **ドキュメンテーション** - コンポーネントの使用方法とAPIの文書化
- **Visual Testing** - UIの視覚的回帰テスト
- **コラボレーション** - デザイナーとの協業促進

#### Story命名規則
```
- Button.tsx → Button.stories.tsx
- LoginForm.tsx → LoginForm.stories.tsx
```

#### Storyディレクトリ構造
```
src/components/
├── ui/
│   └── Button/
│       ├── Button.tsx
│       ├── Button.test.tsx
│       ├── Button.stories.tsx
│       └── index.ts
└── features/
    └── auth/
        └── LoginForm/
            ├── LoginForm.tsx
            ├── LoginForm.test.tsx
            ├── LoginForm.stories.tsx
            └── index.ts
```

#### Storybook設定方針
- **Controls addon** - プロパティの動的変更
- **Actions addon** - イベントハンドリングの確認
- **Docs addon** - 自動生成ドキュメント
- **Accessibility addon** - アクセシビリティチェック

### 4. 開発プロセス

#### コンポーネント開発の流れ
1. **型定義** - エンティティとプロップスの型を定義
2. **Storybook** - コンポーネントのストーリーを作成
3. **TDD実装** - テストファースト・アプローチでコンポーネントを実装
4. **統合** - 上位コンポーネントやページとの統合
5. **E2Eテスト** - ユーザーシナリオのテスト
6. **リファクタリング** - コードの品質向上

#### コーディング規約
- **関数コンポーネント** - クラスコンポーネントは使用しない
- **TypeScript Strict Mode** - 厳格な型チェック
- **ESLint + Prettier** - コードフォーマットとリント
- **命名規則** - PascalCase（コンポーネント）、camelCase（関数・変数）

### 5. 状態管理

#### 状態管理の方針
- **ローカル状態** - `useState`、`useReducer`
- **サーバー状態** - React Query / SWR
- **グローバル状態** - Context API（小規模）、Zustand（大規模）

#### 実装パターン
```typescript
// カスタムフックによる状態管理
export const useAuth = () => {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(false);
  
  const login = useCallback(async (credentials: LoginCredentials) => {
    setLoading(true);
    try {
      const user = await authService.login(credentials);
      setUser(user);
    } finally {
      setLoading(false);
    }
  }, []);

  return { user, loading, login };
};
```

### 6. パフォーマンス最適化

#### 最適化戦略
- **Code Splitting** - React.lazy とSuspense
- **Memoization** - React.memo、useMemo、useCallback
- **Bundle Analysis** - webpack-bundle-analyzer
- **Lazy Loading** - 画像とコンポーネントの遅延読み込み

## Consequences

### Positive
- 一貫性のあるコンポーネント設計とアーキテクチャ
- テストカバレッジの向上とバグの早期発見
- ビジネスロジックとUIの明確な分離
- Storybookによる効率的なUI開発とドキュメンテーション
- 保守性と拡張性の向上
- チーム間のコラボレーション促進

### Negative
- 初期学習コストが必要
- 小規模なコンポーネントでもある程度の構造化が必要
- Storybookメンテナンスのオーバーヘッド
- テスト作成の工数増加

## Implementation Notes

### 段階的導入
1. **Phase 1** - 基本的なテスト環境とStorybookの導入
2. **Phase 2** - 新規コンポーネント開発時の標準適用
3. **Phase 3** - 既存コンポーネントのリファクタリング
4. **Phase 4** - E2Eテストとビジュアルテストの導入

### サンプル実装の提供
- `src/components/samples/` ディレクトリにサンプルコードを配置
- TDD、DDD、Storybookの実践例を提供
- コンポーネント設計パターンの参考実装

### 継続的改善
- 開発チームのフィードバックに基づく標準の見直し
- React/TypeScriptのベストプラクティスの変化に応じた更新
- パフォーマンス指標とユーザビリティの継続的な測定

## Compliance
この決定はADR-002 Technology Selection PolicyとADR-003 Frontend Technology Stackに準拠している：
- React、TypeScript、Tailwind CSSの技術選択と整合性を保つ
- 安定した開発パターンとツールチェーンの使用
- セキュリティと性能を重視した設計
- バックエンドのADR-006との一貫性を保持