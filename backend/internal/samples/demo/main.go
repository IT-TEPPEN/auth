// Package main demonstrates integration of all DDD layers for demonstration purposes.
// このパッケージはサンプル実装であり、実際のプロダクションコードではありません。
// This package is a sample implementation and not intended for production use.
// TODO: プロダクション準備時に削除すること / Remove when preparing for production

package main

import (
	"context"
	"fmt"
	"log"

	"github.com/IT-TEPPEN/auth/internal/samples/application/usecases"
	"github.com/IT-TEPPEN/auth/internal/samples/domain/services"
	"github.com/IT-TEPPEN/auth/internal/samples/infrastructure/repositories"
)

// main demonstrates how all the DDD layers work together
// すべてのDDDレイヤーがどのように連携するかを示す
func main() {
	fmt.Println("🚀 DDD & TDD Sample Integration Demo")
	fmt.Println("====================================")
	fmt.Println("⚠️  This is a sample implementation for demonstration purposes")
	fmt.Println("⚠️  Remove this file before production deployment")
	fmt.Println()

	ctx := context.Background()

	// 1. Infrastructure Layer - リポジトリの実装
	// Infrastructure Layer - Repository implementation
	fmt.Println("1. Setting up Infrastructure Layer...")
	userRepo := repositories.NewInMemoryUserRepository()
	fmt.Println("   ✓ In-memory user repository created")

	// 2. Domain Layer - ドメインサービスの作成
	// Domain Layer - Domain service creation
	fmt.Println("2. Setting up Domain Layer...")
	userService := services.NewUserService(userRepo)
	fmt.Println("   ✓ User domain service created")

	// 3. Application Layer - ユースケースの作成
	// Application Layer - Use case creation
	fmt.Println("3. Setting up Application Layer...")
	registerUseCase := usecases.NewRegisterUserUseCase(userService)
	checkEmailUseCase := usecases.NewCheckEmailAvailabilityUseCase(userService)
	fmt.Println("   ✓ User registration use case created")
	fmt.Println("   ✓ Email availability check use case created")

	fmt.Println()
	fmt.Println("🧪 Running Sample Operations...")
	fmt.Println("==============================")

	// デモ操作 1: メールアドレスの利用可能性チェック
	// Demo operation 1: Check email availability
	fmt.Println("1. Checking email availability...")
	checkReq := usecases.CheckEmailAvailabilityRequest{
		Email: "demo@example.com",
	}

	checkResp, err := checkEmailUseCase.Execute(ctx, checkReq)
	if err != nil {
		log.Fatalf("Failed to check email availability: %v", err)
	}
	fmt.Printf("   Email: %s\n", checkReq.Email)
	fmt.Printf("   Available: %t\n", checkResp.Available)
	fmt.Printf("   Message: %s\n", checkResp.Message)

	// デモ操作 2: ユーザー登録
	// Demo operation 2: User registration
	fmt.Println("\n2. Registering a new user...")
	registerReq := usecases.RegisterUserRequest{
		Email:    "demo@example.com",
		Username: "demouser",
	}

	registerResp, err := registerUseCase.Execute(ctx, registerReq)
	if err != nil {
		log.Fatalf("Failed to register user: %v", err)
	}
	fmt.Printf("   User ID: %s\n", registerResp.ID)
	fmt.Printf("   Email: %s\n", registerResp.Email)
	fmt.Printf("   Username: %s\n", registerResp.Username)
	fmt.Printf("   Message: %s\n", registerResp.Message)

	// デモ操作 3: 再度メールアドレスの利用可能性チェック
	// Demo operation 3: Check email availability again
	fmt.Println("\n3. Checking email availability again...")
	checkResp2, err := checkEmailUseCase.Execute(ctx, checkReq)
	if err != nil {
		log.Fatalf("Failed to check email availability: %v", err)
	}
	fmt.Printf("   Email: %s\n", checkReq.Email)
	fmt.Printf("   Available: %t\n", checkResp2.Available)
	fmt.Printf("   Message: %s\n", checkResp2.Message)

	// デモ操作 4: 重複メールでのユーザー登録試行
	// Demo operation 4: Attempt to register user with duplicate email
	fmt.Println("\n4. Attempting to register user with duplicate email...")
	duplicateReq := usecases.RegisterUserRequest{
		Email:    "demo@example.com",
		Username: "anotheruser",
	}

	_, err = registerUseCase.Execute(ctx, duplicateReq)
	if err != nil {
		fmt.Printf("   Expected error occurred: %s\n", err.Error())
	} else {
		fmt.Println("   ❌ ERROR: Should have failed due to duplicate email")
	}

	fmt.Println()
	fmt.Println("✅ Demo completed successfully!")
	fmt.Println()
	fmt.Println("📚 Key DDD & TDD Principles Demonstrated:")
	fmt.Println("   • Layered architecture with clear separation of concerns")
	fmt.Println("   • Domain-driven design with business logic in domain layer")
	fmt.Println("   • Repository pattern for data access abstraction")
	fmt.Println("   • Use case pattern for application logic")
	fmt.Println("   • Comprehensive unit testing with high coverage")
	fmt.Println("   • Dependency injection and interface-based design")
	fmt.Println()
	fmt.Println("⚠️  Remember to remove this sample code before production!")
}
