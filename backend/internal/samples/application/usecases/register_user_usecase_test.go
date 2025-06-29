// Package usecases contains application use cases for demonstration purposes.
// このパッケージはサンプル実装であり、実際のプロダクションコードではありません。
// This package is a sample implementation and not intended for production use.
// TODO: プロダクション準備時に削除すること / Remove when preparing for production

package usecases

import (
	"context"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/samples/domain/entities"
	"github.com/IT-TEPPEN/auth/internal/samples/domain/services"
)

// mockUserRepository for testing (reused from services test)
type mockUserRepository struct {
	users      map[string]*entities.User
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

func TestRegisterUserUseCase_Execute(t *testing.T) {
	repo := newMockUserRepository()
	userService := services.NewUserService(repo)
	useCase := NewRegisterUserUseCase(userService)
	ctx := context.Background()

	tests := []struct {
		name        string
		request     RegisterUserRequest
		setupFunc   func()
		wantErr     bool
		expectedErr string
	}{
		{
			name: "successful registration",
			request: RegisterUserRequest{
				Email:    "test@example.com",
				Username: "testuser",
			},
			wantErr: false,
		},
		{
			name: "duplicate email",
			request: RegisterUserRequest{
				Email:    "duplicate@example.com",
				Username: "testuser2",
			},
			setupFunc: func() {
				// Pre-register a user with the same email
				existingUser, _ := entities.NewUser("duplicate@example.com", "existing")
				repo.Save(ctx, existingUser)
			},
			wantErr:     true,
			expectedErr: "user with this email already exists",
		},
		{
			name: "missing email",
			request: RegisterUserRequest{
				Username: "testuser",
			},
			wantErr:     true,
			expectedErr: "email is required",
		},
		{
			name: "missing username",
			request: RegisterUserRequest{
				Email: "test@example.com",
			},
			wantErr:     true,
			expectedErr: "username is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setupFunc != nil {
				tt.setupFunc()
			}

			response, err := useCase.Execute(ctx, tt.request)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Execute() expected error but got none")
					return
				}
				if tt.expectedErr != "" && err.Error() != tt.expectedErr {
					t.Errorf("Execute() error = %v, want %v", err.Error(), tt.expectedErr)
				}
				return
			}

			if err != nil {
				t.Errorf("Execute() unexpected error: %v", err)
				return
			}

			if response == nil {
				t.Error("Execute() response is nil")
				return
			}

			if response.Email != tt.request.Email {
				t.Errorf("Execute() response email = %v, want %v", response.Email, tt.request.Email)
			}

			if response.Username != tt.request.Username {
				t.Errorf("Execute() response username = %v, want %v", response.Username, tt.request.Username)
			}

			if response.ID == "" {
				t.Error("Execute() response ID is empty")
			}

			if response.Message == "" {
				t.Error("Execute() response message is empty")
			}
		})
	}
}

func TestCheckEmailAvailabilityUseCase_Execute(t *testing.T) {
	repo := newMockUserRepository()
	userService := services.NewUserService(repo)
	useCase := NewCheckEmailAvailabilityUseCase(userService)
	ctx := context.Background()

	// Setup: Create a test user
	existingUser, _ := entities.NewUser("taken@example.com", "user")
	repo.Save(ctx, existingUser)

	tests := []struct {
		name               string
		request            CheckEmailAvailabilityRequest
		wantErr            bool
		expectedErr        string
		expectedAvailable  bool
	}{
		{
			name: "available email",
			request: CheckEmailAvailabilityRequest{
				Email: "available@example.com",
			},
			wantErr:           false,
			expectedAvailable: true,
		},
		{
			name: "taken email",
			request: CheckEmailAvailabilityRequest{
				Email: "taken@example.com",
			},
			wantErr:           false,
			expectedAvailable: false,
		},
		{
			name: "missing email",
			request: CheckEmailAvailabilityRequest{
				Email: "",
			},
			wantErr:     true,
			expectedErr: "email is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, err := useCase.Execute(ctx, tt.request)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Execute() expected error but got none")
					return
				}
				if tt.expectedErr != "" && err.Error() != tt.expectedErr {
					t.Errorf("Execute() error = %v, want %v", err.Error(), tt.expectedErr)
				}
				return
			}

			if err != nil {
				t.Errorf("Execute() unexpected error: %v", err)
				return
			}

			if response == nil {
				t.Error("Execute() response is nil")
				return
			}

			if response.Available != tt.expectedAvailable {
				t.Errorf("Execute() response available = %v, want %v", response.Available, tt.expectedAvailable)
			}

			if response.Message == "" {
				t.Error("Execute() response message is empty")
			}
		})
	}
}