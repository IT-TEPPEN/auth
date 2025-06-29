# CI/CD セットアップガイド

## 概要
このプロジェクトではGitHub Actionsを使用してContinuous Integration (CI) とContinuous Deployment (CD) を実装しています。

## ファイル構成

### GitHub Actions ワークフロー
- `.github/workflows/ci.yml` - テスト実行用CI
- `.github/workflows/docker.yml` - Docker Hub へのプッシュ用

### Docker設定
- `Dockerfile` - フルアプリケーション用（フロントエンド + バックエンド）
- `backend/Dockerfile` - バックエンドのみ用
- `frontend/Dockerfile` - フロントエンドのみ用（Nginx）
- `docker-compose.prod.yml` - プロダクション用Docker Compose

## CI/CD パイプライン

### 1. CI ワークフロー (ci.yml)

**トリガー条件:**
- `main`, `develop` ブランチへのプッシュ
- `main`, `develop` ブランチへのプルリクエスト

**実行内容:**
1. **Backend Tests**
   - Go 1.23 セットアップ
   - 依存関係のキャッシュ
   - `go test ./...` 実行
   - `go vet ./...` 実行

2. **Frontend Tests**
   - Node.js 22 セットアップ
   - npm 依存関係のキャッシュ
   - ESLint実行
   - TypeScript型チェック
   - Vitest テスト実行

3. **Build**
   - フロントエンドビルド（React → 静的ファイル）
   - バックエンドビルド（Go → バイナリ）
   - ビルド成果物をアーティファクトとして保存

### 2. Docker ワークフロー (docker.yml)

**トリガー条件:**
- `main` ブランチへのプッシュ
- `v*` タグのプッシュ
- リリース公開

**実行内容:**
1. **Docker Hub ログイン**
   - `DOCKER_USERNAME` と `DOCKER_PASSWORD` シークレットを使用

2. **イメージビルド・プッシュ**
   - フルアプリケーションイメージ: `{repository}`
   - バックエンドのみイメージ: `{repository}-backend`
   - フロントエンドのみイメージ: `{repository}-frontend`

## セットアップ手順

### 1. Docker Hub シークレット設定

GitHub リポジトリの Settings > Secrets and variables > Actions で以下を設定:

```
DOCKER_USERNAME: your-dockerhub-username
DOCKER_PASSWORD: your-dockerhub-password-or-token
```

### 2. ローカルテスト

```bash
# 依存関係インストール
make setup

# テスト実行
make test

# ビルド実行
make build

# Docker Compose でプロダクション環境テスト
docker-compose -f docker-compose.prod.yml up --build
```

### 3. パイプライン動作確認

1. **CI テスト確認:**
   ```bash
   git checkout -b feature/test-ci
   # 何かしらの変更を加える
   git commit -am "Test CI pipeline"
   git push origin feature/test-ci
   # プルリクエストを作成して CI 実行を確認
   ```

2. **Docker プッシュ確認:**
   ```bash
   git checkout main
   git tag v1.0.0
   git push origin v1.0.0
   # Docker イメージのビルド・プッシュを確認
   ```

## Docker イメージの使用方法

### フルアプリケーション
```bash
docker run -p 8080:8080 your-dockerhub-username/auth:latest
```

### バックエンドのみ
```bash
docker run -p 8080:8080 your-dockerhub-username/auth-backend:latest
```

### フロントエンドのみ
```bash
docker run -p 80:80 your-dockerhub-username/auth-frontend:latest
```

## トラブルシューティング

### よくある問題

1. **テストが失敗する**
   - ローカルで `make test` を実行して問題を特定
   - 依存関係が最新か確認: `make setup`

2. **Docker Hub プッシュが失敗する**
   - シークレットが正しく設定されているか確認
   - Docker Hub のアクセス権限を確認

3. **ビルドが失敗する**
   - ローカルで `make build` を実行して問題を特定
   - Node.js/Go のバージョンが CI と一致しているか確認

### ログの確認方法

GitHub リポジトリの "Actions" タブでワークフローの実行結果とログを確認できます。

## カスタマイズ

### 追加のテスト環境

新しいテスト環境やサービスを追加する場合は、`.github/workflows/ci.yml` にジョブを追加してください。

### Docker イメージの最適化

ビルド時間短縮のため、以下の最適化が実装されています：
- マルチステージビルド
- レイヤーキャッシュ（GitHub Actions Cache）
- Alpine Linux ベースイメージ

### セキュリティ考慮事項

- シークレットは GitHub Secrets で管理
- Docker イメージは非 root ユーザーで実行推奨
- 定期的な依存関係セキュリティ更新