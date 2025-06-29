#!/bin/bash

# CI/CD パイプライン動作確認スクリプト
# CI/CD Pipeline Verification Script

echo "🚀 CI/CD パイプライン動作確認を開始します..."
echo "🚀 Starting CI/CD pipeline verification..."
echo ""

# Step 1: 依存関係チェック
echo "📦 Step 1: 依存関係セットアップ / Setting up dependencies"
make setup
if [ $? -ne 0 ]; then
    echo "❌ 依存関係セットアップに失敗しました / Dependency setup failed"
    exit 1
fi
echo "✅ 依存関係セットアップ完了 / Dependencies setup completed"
echo ""

# Step 2: テスト実行
echo "🧪 Step 2: テスト実行 / Running tests"
make test
if [ $? -ne 0 ]; then
    echo "❌ テストに失敗しました / Tests failed"
    exit 1
fi
echo "✅ 全てのテストが成功しました / All tests passed"
echo ""

# Step 3: リンター実行
echo "🔍 Step 3: リンター実行 / Running linters"
make lint
if [ $? -ne 0 ]; then
    echo "⚠️ リンターで警告がありました / Linter warnings found"
else
    echo "✅ リンターチェック完了 / Linter checks passed"
fi
echo ""

# Step 4: ビルド実行
echo "🔨 Step 4: ビルド実行 / Building applications"
make build
if [ $? -ne 0 ]; then
    echo "❌ ビルドに失敗しました / Build failed"
    exit 1
fi
echo "✅ ビルド完了 / Build completed"
echo ""

# Step 5: アプリケーション動作確認
echo "🌐 Step 5: アプリケーション動作確認 / Testing application"
echo "サーバーを起動中... / Starting server..."
./bin/auth-server &
SERVER_PID=$!
sleep 3

# ヘルスチェック
HEALTH_RESPONSE=$(curl -s http://localhost:8080/health)
if echo "$HEALTH_RESPONSE" | grep -q "healthy"; then
    echo "✅ ヘルスチェック成功: $HEALTH_RESPONSE"
    echo "✅ Health check passed: $HEALTH_RESPONSE"
else
    echo "❌ ヘルスチェック失敗 / Health check failed"
    kill $SERVER_PID
    exit 1
fi

# フロントエンド確認
FRONTEND_RESPONSE=$(curl -s http://localhost:8080/ | head -1)
if echo "$FRONTEND_RESPONSE" | grep -q "<!doctype html>"; then
    echo "✅ フロントエンド配信確認 / Frontend serving confirmed"
else
    echo "❌ フロントエンド配信失敗 / Frontend serving failed"
    kill $SERVER_PID
    exit 1
fi

# サーバー停止
kill $SERVER_PID
echo ""

# 最終結果
echo "🎉 全ての確認が完了しました！ / All verifications completed successfully!"
echo ""
echo "📋 確認完了項目 / Completed verifications:"
echo "   ✅ 依存関係セットアップ / Dependencies setup"
echo "   ✅ バックエンドテスト / Backend tests"
echo "   ✅ フロントエンドテスト / Frontend tests"
echo "   ✅ アプリケーションビルド / Application build"
echo "   ✅ サーバー起動・ヘルスチェック / Server startup & health check"
echo "   ✅ フロントエンド配信 / Frontend serving"
echo ""
echo "🔗 GitHub Actions でも同様のテストが自動実行されます"
echo "🔗 GitHub Actions will run similar tests automatically"
echo ""
echo "📚 詳細は docs/ci-cd-setup.md を参照してください"
echo "📚 See docs/ci-cd-setup.md for more details"