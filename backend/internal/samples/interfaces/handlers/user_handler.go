// Package handlers contains HTTP handlers for demonstration purposes.
// このパッケージはサンプル実装であり、実際のプロダクションコードではありません。
// This package is a sample implementation and not intended for production use.
// TODO: プロダクション準備時に削除すること / Remove when preparing for production

package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/IT-TEPPEN/auth/internal/samples/application/usecases"
)

// UserHandler handles HTTP requests related to users
// ユーザー関連のHTTPリクエストを処理
type UserHandler struct {
	registerUseCase           *usecases.RegisterUserUseCase
	checkEmailAvailUseCase    *usecases.CheckEmailAvailabilityUseCase
}

// NewUserHandler creates a new UserHandler instance
// 新しいUserHandlerインスタンスを作成
func NewUserHandler(
	registerUseCase *usecases.RegisterUserUseCase,
	checkEmailAvailUseCase *usecases.CheckEmailAvailabilityUseCase,
) *UserHandler {
	return &UserHandler{
		registerUseCase:        registerUseCase,
		checkEmailAvailUseCase: checkEmailAvailUseCase,
	}
}

// RegisterUser handles user registration requests
// ユーザー登録リクエストを処理
func (h *UserHandler) RegisterUser(c *gin.Context) {
	var req usecases.RegisterUserRequest

	// リクエストボディをバインド
	// Bind request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// ユースケースを実行
	// Execute use case
	response, err := h.registerUseCase.Execute(c.Request.Context(), req)
	if err != nil {
		// ビジネスロジックエラーの場合は400を返す
		// Return 400 for business logic errors
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Registration failed",
			"details": err.Error(),
		})
		return
	}

	// 成功レスポンス
	// Success response
	c.JSON(http.StatusCreated, response)
}

// CheckEmailAvailability handles email availability check requests
// メールアドレス利用可能性チェックリクエストを処理
func (h *UserHandler) CheckEmailAvailability(c *gin.Context) {
	email := c.Query("email")
	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Email parameter is required",
		})
		return
	}

	req := usecases.CheckEmailAvailabilityRequest{
		Email: email,
	}

	// ユースケースを実行
	// Execute use case
	response, err := h.checkEmailAvailUseCase.Execute(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Email availability check failed",
			"details": err.Error(),
		})
		return
	}

	// 成功レスポンス
	// Success response
	c.JSON(http.StatusOK, response)
}

// SetupRoutes sets up the routes for user operations
// ユーザー操作のルートを設定
func (h *UserHandler) SetupRoutes(router *gin.Engine) {
	// サンプルAPIグループ（プロダクションでは削除する）
	// Sample API group (remove in production)
	sampleAPI := router.Group("/samples/api/v1")
	{
		sampleAPI.POST("/users/register", h.RegisterUser)
		sampleAPI.GET("/users/check-email", h.CheckEmailAvailability)
	}
}