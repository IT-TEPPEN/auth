// Package usecases contains application use cases for demonstration purposes.
// このパッケージはサンプル実装であり、実際のプロダクションコードではありません。
// This package is a sample implementation and not intended for production use.
// TODO: プロダクション準備時に削除すること / Remove when preparing for production

package usecases

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/samples/domain/services"
)

// RegisterUserRequest represents the input for user registration
// ユーザー登録のための入力データ
type RegisterUserRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
}

// RegisterUserResponse represents the output of user registration
// ユーザー登録の出力データ
type RegisterUserResponse struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	Message  string `json:"message"`
}

// RegisterUserUseCase handles user registration business logic
// ユーザー登録のビジネスロジックを処理
type RegisterUserUseCase struct {
	userService *services.UserService
}

// NewRegisterUserUseCase creates a new RegisterUserUseCase instance
// 新しいRegisterUserUseCaseインスタンスを作成
func NewRegisterUserUseCase(userService *services.UserService) *RegisterUserUseCase {
	return &RegisterUserUseCase{
		userService: userService,
	}
}

// Execute performs the user registration operation
// ユーザー登録操作を実行
func (uc *RegisterUserUseCase) Execute(ctx context.Context, req RegisterUserRequest) (*RegisterUserResponse, error) {
	// 入力検証
	// Input validation
	if req.Email == "" {
		return nil, errors.New("email is required")
	}
	if req.Username == "" {
		return nil, errors.New("username is required")
	}

	// ビジネスルールの実行（ドメインサービス経由）
	// Execute business rules through domain service
	user, err := uc.userService.CreateUser(ctx, req.Email, req.Username)
	if err != nil {
		return nil, err
	}

	// レスポンスの構築
	// Build response
	response := &RegisterUserResponse{
		ID:       user.ID,
		Email:    user.Email,
		Username: user.Username,
		Message:  "User registered successfully",
	}

	return response, nil
}

// CheckEmailAvailabilityRequest represents the input for email availability check
// メールアドレス利用可能性チェックのための入力データ
type CheckEmailAvailabilityRequest struct {
	Email string `json:"email"`
}

// CheckEmailAvailabilityResponse represents the output of email availability check
// メールアドレス利用可能性チェックの出力データ
type CheckEmailAvailabilityResponse struct {
	Available bool   `json:"available"`
	Message   string `json:"message"`
}

// CheckEmailAvailabilityUseCase handles email availability checking
// メールアドレス利用可能性チェックを処理
type CheckEmailAvailabilityUseCase struct {
	userService *services.UserService
}

// NewCheckEmailAvailabilityUseCase creates a new CheckEmailAvailabilityUseCase instance
// 新しいCheckEmailAvailabilityUseCaseインスタンスを作成
func NewCheckEmailAvailabilityUseCase(userService *services.UserService) *CheckEmailAvailabilityUseCase {
	return &CheckEmailAvailabilityUseCase{
		userService: userService,
	}
}

// Execute performs the email availability check operation
// メールアドレス利用可能性チェック操作を実行
func (uc *CheckEmailAvailabilityUseCase) Execute(ctx context.Context, req CheckEmailAvailabilityRequest) (*CheckEmailAvailabilityResponse, error) {
	// 入力検証
	// Input validation
	if req.Email == "" {
		return nil, errors.New("email is required")
	}

	// ビジネスルールの実行
	// Execute business rules
	available, err := uc.userService.IsEmailAvailable(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	// レスポンスの構築
	// Build response
	message := "Email is available"
	if !available {
		message = "Email is already taken"
	}

	response := &CheckEmailAvailabilityResponse{
		Available: available,
		Message:   message,
	}

	return response, nil
}
