// Package services contains domain services for demonstration purposes.
// このパッケージはサンプル実装であり、実際のプロダクションコードではありません。
// This package is a sample implementation and not intended for production use.
// TODO: プロダクション準備時に削除すること / Remove when preparing for production

package services

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/samples/domain/entities"
	"github.com/IT-TEPPEN/auth/internal/samples/domain/repositories"
)

// UserService provides domain logic for user operations
// ユーザー操作のドメインロジックを提供
type UserService struct {
	userRepo repositories.UserRepository
}

// NewUserService creates a new UserService instance
// 新しいUserServiceインスタンスを作成
func NewUserService(userRepo repositories.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user with email uniqueness validation
// メールアドレスの一意性検証付きで新しいユーザーを作成
func (s *UserService) CreateUser(ctx context.Context, email, username string) (*entities.User, error) {
	// ドメインルール: メールアドレスは一意である必要がある
	// Domain rule: Email address must be unique
	existingUser, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	// 新しいユーザーエンティティを作成
	// Create new user entity
	user, err := entities.NewUser(email, username)
	if err != nil {
		return nil, err
	}

	// エンティティを永続化
	// Persist the entity
	if err := s.userRepo.Save(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// UpdateUserEmail updates a user's email with uniqueness validation
// メールアドレスの一意性検証付きでユーザーのメールアドレスを更新
func (s *UserService) UpdateUserEmail(ctx context.Context, userID, newEmail string) error {
	// 既存ユーザーを取得
	// Retrieve existing user
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	// 新しいメールアドレスが既に使用されていないかチェック
	// Check if new email is not already in use
	existingUser, err := s.userRepo.FindByEmail(ctx, newEmail)
	if err != nil {
		return err
	}
	if existingUser != nil && existingUser.ID != userID {
		return errors.New("email already in use by another user")
	}

	// メールアドレスを更新
	// Update email address
	if err := user.UpdateEmail(newEmail); err != nil {
		return err
	}

	// 変更を永続化
	// Persist changes
	return s.userRepo.Save(ctx, user)
}

// IsEmailAvailable checks if an email address is available for use
// メールアドレスが使用可能かどうかをチェック
func (s *UserService) IsEmailAvailable(ctx context.Context, email string) (bool, error) {
	existingUser, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return false, err
	}
	return existingUser == nil, nil
}
