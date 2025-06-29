// Package repositories contains repository implementations for demonstration purposes.
// このパッケージはサンプル実装であり、実際のプロダクションコードではありません。
// This package is a sample implementation and not intended for production use.
// TODO: プロダクション準備時に削除すること / Remove when preparing for production

package repositories

import (
	"context"
	"errors"
	"sync"

	"github.com/IT-TEPPEN/auth/internal/samples/domain/entities"
	"github.com/IT-TEPPEN/auth/internal/samples/domain/repositories"
)

// InMemoryUserRepository provides an in-memory implementation of UserRepository
// UserRepositoryのインメモリ実装を提供（サンプル用）
type InMemoryUserRepository struct {
	mu         sync.RWMutex
	users      map[string]*entities.User
	emailIndex map[string]string
	nextID     int
}

// NewInMemoryUserRepository creates a new in-memory user repository
// 新しいインメモリユーザーリポジトリを作成
func NewInMemoryUserRepository() repositories.UserRepository {
	return &InMemoryUserRepository{
		users:      make(map[string]*entities.User),
		emailIndex: make(map[string]string),
		nextID:     1,
	}
}

// FindByID retrieves a user by their ID
// IDによってユーザーを取得
func (r *InMemoryUserRepository) FindByID(ctx context.Context, id string) (*entities.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, nil
	}

	// Return a copy to prevent external modifications
	// 外部での変更を防ぐためにコピーを返す
	userCopy := *user
	return &userCopy, nil
}

// FindByEmail retrieves a user by their email address
// メールアドレスによってユーザーを取得
func (r *InMemoryUserRepository) FindByEmail(ctx context.Context, email string) (*entities.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	userID, exists := r.emailIndex[email]
	if !exists {
		return nil, nil
	}

	user, exists := r.users[userID]
	if !exists {
		// Inconsistent state - cleanup index
		delete(r.emailIndex, email)
		return nil, nil
	}

	// Return a copy to prevent external modifications
	// 外部での変更を防ぐためにコピーを返す
	userCopy := *user
	return &userCopy, nil
}

// Save persists a user entity
// ユーザーエンティティを永続化
func (r *InMemoryUserRepository) Save(ctx context.Context, user *entities.User) error {
	if user == nil {
		return errors.New("user cannot be nil")
	}

	// Validate user entity
	// ユーザーエンティティを検証
	if err := user.IsValid(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Generate ID for new users
	// 新しいユーザーにIDを生成
	if user.ID == "" {
		user.ID = r.generateID()
	}

	// Check for email conflicts (excluding the current user)
	// メールアドレスの重複をチェック（現在のユーザーを除く）
	if existingUserID, exists := r.emailIndex[user.Email]; exists && existingUserID != user.ID {
		return errors.New("user with this email already exists")
	}

	// Save the user
	// ユーザーを保存
	userCopy := *user
	r.users[user.ID] = &userCopy
	r.emailIndex[user.Email] = user.ID

	return nil
}

// Delete removes a user by their ID
// IDによってユーザーを削除
func (r *InMemoryUserRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[id]
	if !exists {
		return nil // No error if user doesn't exist (idempotent operation)
	}

	// Remove from both maps
	// 両方のマップから削除
	delete(r.emailIndex, user.Email)
	delete(r.users, id)

	return nil
}

// List retrieves users with pagination
// ページネーション付きでユーザーのリストを取得
func (r *InMemoryUserRepository) List(ctx context.Context, offset, limit int) ([]*entities.User, error) {
	if offset < 0 {
		return nil, errors.New("offset cannot be negative")
	}
	if limit <= 0 {
		return nil, errors.New("limit must be positive")
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	// Convert map to slice for pagination
	// ページネーションのためにマップをスライスに変換
	var allUsers []*entities.User
	for _, user := range r.users {
		userCopy := *user
		allUsers = append(allUsers, &userCopy)
	}

	// Apply pagination
	// ページネーションを適用
	totalUsers := len(allUsers)
	if offset >= totalUsers {
		return []*entities.User{}, nil
	}

	end := offset + limit
	if end > totalUsers {
		end = totalUsers
	}

	return allUsers[offset:end], nil
}

// generateID generates a new ID for a user
// ユーザーのための新しいIDを生成
func (r *InMemoryUserRepository) generateID() string {
	id := r.nextID
	r.nextID++
	return "user_" + string(rune(id))
}
