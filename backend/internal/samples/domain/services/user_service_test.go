// Package services contains domain services for demonstration purposes.
// このパッケージはサンプル実装であり、実際のプロダクションコードではありません。
// This package is a sample implementation and not intended for production use.
// TODO: プロダクション準備時に削除すること / Remove when preparing for production

package services

import (
	"context"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/samples/domain/entities"
)

// mockUserRepository implements UserRepository for testing
type mockUserRepository struct {
	users map[string]*entities.User
	// emailIndex maps email to user ID for quick lookup
	emailIndex map[string]string
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users:      make(map[string]*entities.User),
		emailIndex: make(map[string]string),
	}
}

func (m *mockUserRepository) FindByID(ctx context.Context, id string) (*entities.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, nil
	}
	return user, nil
}

func (m *mockUserRepository) FindByEmail(ctx context.Context, email string) (*entities.User, error) {
	userID, exists := m.emailIndex[email]
	if !exists {
		return nil, nil
	}
	return m.users[userID], nil
}

func (m *mockUserRepository) Save(ctx context.Context, user *entities.User) error {
	if user.ID == "" {
		// Generate ID for new user (in real implementation, this would be handled differently)
		user.ID = "user_" + user.Email
	}
	m.users[user.ID] = user
	m.emailIndex[user.Email] = user.ID
	return nil
}

func (m *mockUserRepository) Delete(ctx context.Context, id string) error {
	user, exists := m.users[id]
	if exists {
		delete(m.emailIndex, user.Email)
		delete(m.users, id)
	}
	return nil
}

func (m *mockUserRepository) List(ctx context.Context, offset, limit int) ([]*entities.User, error) {
	var users []*entities.User
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

func TestUserService_CreateUser(t *testing.T) {
	repo := newMockUserRepository()
	service := NewUserService(repo)
	ctx := context.Background()

	tests := []struct {
		name         string
		email        string
		username     string
		setupFunc    func()
		wantErr      bool
		expectedErr  string
	}{
		{
			name:     "successful user creation",
			email:    "test@example.com",
			username: "testuser",
			wantErr:  false,
		},
		{
			name:     "duplicate email",
			email:    "duplicate@example.com",
			username: "testuser2",
			setupFunc: func() {
				// Create a user with the same email first
				existingUser, _ := entities.NewUser("duplicate@example.com", "existing")
				repo.Save(ctx, existingUser)
			},
			wantErr:     true,
			expectedErr: "user with this email already exists",
		},
		{
			name:        "invalid email",
			email:       "",
			username:    "testuser",
			wantErr:     true,
			expectedErr: "email is required",
		},
		{
			name:        "invalid username",
			email:       "valid@example.com",
			username:    "",
			wantErr:     true,
			expectedErr: "username is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setupFunc != nil {
				tt.setupFunc()
			}

			user, err := service.CreateUser(ctx, tt.email, tt.username)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CreateUser() expected error but got none")
					return
				}
				if tt.expectedErr != "" && err.Error() != tt.expectedErr {
					t.Errorf("CreateUser() error = %v, want %v", err.Error(), tt.expectedErr)
				}
				return
			}

			if err != nil {
				t.Errorf("CreateUser() unexpected error: %v", err)
				return
			}

			if user.Email != tt.email {
				t.Errorf("CreateUser() email = %v, want %v", user.Email, tt.email)
			}

			if user.Username != tt.username {
				t.Errorf("CreateUser() username = %v, want %v", user.Username, tt.username)
			}

			// Verify user is saved in repository
			savedUser, err := repo.FindByEmail(ctx, tt.email)
			if err != nil {
				t.Errorf("Failed to find saved user: %v", err)
			}
			if savedUser == nil {
				t.Error("User not found in repository after creation")
			}
		})
	}
}

func TestUserService_UpdateUserEmail(t *testing.T) {
	repo := newMockUserRepository()
	service := NewUserService(repo)
	ctx := context.Background()

	// Setup: Create test users
	user1, _ := entities.NewUser("user1@example.com", "user1")
	user1.ID = "user1"
	repo.Save(ctx, user1)

	user2, _ := entities.NewUser("user2@example.com", "user2")
	user2.ID = "user2"
	repo.Save(ctx, user2)

	tests := []struct {
		name        string
		userID      string
		newEmail    string
		wantErr     bool
		expectedErr string
	}{
		{
			name:     "successful email update",
			userID:   "user1",
			newEmail: "newemail@example.com",
			wantErr:  false,
		},
		{
			name:        "user not found",
			userID:      "nonexistent",
			newEmail:    "new@example.com",
			wantErr:     true,
			expectedErr: "user not found",
		},
		{
			name:        "email already in use",
			userID:      "user1",
			newEmail:    "user2@example.com",
			wantErr:     true,
			expectedErr: "email already in use by another user",
		},
		{
			name:        "empty email",
			userID:      "user1",
			newEmail:    "",
			wantErr:     true,
			expectedErr: "email cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.UpdateUserEmail(ctx, tt.userID, tt.newEmail)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UpdateUserEmail() expected error but got none")
					return
				}
				if tt.expectedErr != "" && err.Error() != tt.expectedErr {
					t.Errorf("UpdateUserEmail() error = %v, want %v", err.Error(), tt.expectedErr)
				}
				return
			}

			if err != nil {
				t.Errorf("UpdateUserEmail() unexpected error: %v", err)
				return
			}

			// Verify email was updated
			updatedUser, err := repo.FindByID(ctx, tt.userID)
			if err != nil {
				t.Errorf("Failed to find updated user: %v", err)
			}
			if updatedUser.Email != tt.newEmail {
				t.Errorf("Email not updated. Got %v, want %v", updatedUser.Email, tt.newEmail)
			}
		})
	}
}

func TestUserService_IsEmailAvailable(t *testing.T) {
	repo := newMockUserRepository()
	service := NewUserService(repo)
	ctx := context.Background()

	// Setup: Create a test user
	user, _ := entities.NewUser("taken@example.com", "user")
	repo.Save(ctx, user)

	tests := []struct {
		name      string
		email     string
		want      bool
		wantErr   bool
	}{
		{
			name:    "available email",
			email:   "available@example.com",
			want:    true,
			wantErr: false,
		},
		{
			name:    "taken email",
			email:   "taken@example.com",
			want:    false,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			available, err := service.IsEmailAvailable(ctx, tt.email)

			if tt.wantErr {
				if err == nil {
					t.Errorf("IsEmailAvailable() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("IsEmailAvailable() unexpected error: %v", err)
				return
			}

			if available != tt.want {
				t.Errorf("IsEmailAvailable() = %v, want %v", available, tt.want)
			}
		})
	}
}