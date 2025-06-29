// Package repositories contains repository implementations for demonstration purposes.
// このパッケージはサンプル実装であり、実際のプロダクションコードではありません。
// This package is a sample implementation and not intended for production use.
// TODO: プロダクション準備時に削除すること / Remove when preparing for production

package repositories

import (
	"context"
	"fmt"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/samples/domain/entities"
)

func TestInMemoryUserRepository_Save_and_FindByID(t *testing.T) {
	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	user, err := entities.NewUser("test@example.com", "testuser")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Test Save
	err = repo.Save(ctx, user)
	if err != nil {
		t.Errorf("Save() unexpected error: %v", err)
	}

	if user.ID == "" {
		t.Error("Save() should generate ID for new user")
	}

	// Test FindByID
	foundUser, err := repo.FindByID(ctx, user.ID)
	if err != nil {
		t.Errorf("FindByID() unexpected error: %v", err)
	}

	if foundUser == nil {
		t.Error("FindByID() returned nil user")
		return
	}

	if foundUser.Email != user.Email {
		t.Errorf("FindByID() email = %v, want %v", foundUser.Email, user.Email)
	}

	if foundUser.Username != user.Username {
		t.Errorf("FindByID() username = %v, want %v", foundUser.Username, user.Username)
	}
}

func TestInMemoryUserRepository_FindByEmail(t *testing.T) {
	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	user, err := entities.NewUser("test@example.com", "testuser")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Save user first
	err = repo.Save(ctx, user)
	if err != nil {
		t.Fatalf("Failed to save test user: %v", err)
	}

	// Test FindByEmail
	foundUser, err := repo.FindByEmail(ctx, "test@example.com")
	if err != nil {
		t.Errorf("FindByEmail() unexpected error: %v", err)
	}

	if foundUser == nil {
		t.Error("FindByEmail() returned nil user")
		return
	}

	if foundUser.ID != user.ID {
		t.Errorf("FindByEmail() ID = %v, want %v", foundUser.ID, user.ID)
	}

	// Test with non-existent email
	foundUser, err = repo.FindByEmail(ctx, "nonexistent@example.com")
	if err != nil {
		t.Errorf("FindByEmail() unexpected error: %v", err)
	}

	if foundUser != nil {
		t.Error("FindByEmail() should return nil for non-existent email")
	}
}

func TestInMemoryUserRepository_Save_DuplicateEmail(t *testing.T) {
	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	// Create and save first user
	user1, err := entities.NewUser("duplicate@example.com", "user1")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	err = repo.Save(ctx, user1)
	if err != nil {
		t.Fatalf("Failed to save first user: %v", err)
	}

	// Try to save second user with same email
	user2, err := entities.NewUser("duplicate@example.com", "user2")
	if err != nil {
		t.Fatalf("Failed to create second test user: %v", err)
	}

	err = repo.Save(ctx, user2)
	if err == nil {
		t.Error("Save() should return error for duplicate email")
	}
}

func TestInMemoryUserRepository_Delete(t *testing.T) {
	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	user, err := entities.NewUser("test@example.com", "testuser")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Save user first
	err = repo.Save(ctx, user)
	if err != nil {
		t.Fatalf("Failed to save test user: %v", err)
	}

	// Delete user
	err = repo.Delete(ctx, user.ID)
	if err != nil {
		t.Errorf("Delete() unexpected error: %v", err)
	}

	// Verify user is deleted
	foundUser, err := repo.FindByID(ctx, user.ID)
	if err != nil {
		t.Errorf("FindByID() after delete unexpected error: %v", err)
	}

	if foundUser != nil {
		t.Error("FindByID() after delete should return nil")
	}

	// Verify email index is also cleaned up
	foundUser, err = repo.FindByEmail(ctx, user.Email)
	if err != nil {
		t.Errorf("FindByEmail() after delete unexpected error: %v", err)
	}

	if foundUser != nil {
		t.Error("FindByEmail() after delete should return nil")
	}

	// Test deleting non-existent user (should not error)
	err = repo.Delete(ctx, "nonexistent")
	if err != nil {
		t.Errorf("Delete() non-existent user should not error: %v", err)
	}
}

func TestInMemoryUserRepository_List(t *testing.T) {
	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	// Create and save multiple users
	users := make([]*entities.User, 5)
	for i := 0; i < 5; i++ {
		user, err := entities.NewUser(
			fmt.Sprintf("user%d@example.com", i),
			fmt.Sprintf("user%d", i),
		)
		if err != nil {
			t.Fatalf("Failed to create test user %d: %v", i, err)
		}

		err = repo.Save(ctx, user)
		if err != nil {
			t.Fatalf("Failed to save test user %d: %v", i, err)
		}

		users[i] = user
	}

	// Test pagination
	tests := []struct {
		name         string
		offset       int
		limit        int
		expectedLen  int
		wantErr      bool
	}{
		{
			name:        "first page",
			offset:      0,
			limit:       2,
			expectedLen: 2,
			wantErr:     false,
		},
		{
			name:        "second page",
			offset:      2,
			limit:       2,
			expectedLen: 2,
			wantErr:     false,
		},
		{
			name:        "last page",
			offset:      4,
			limit:       2,
			expectedLen: 1,
			wantErr:     false,
		},
		{
			name:        "offset beyond range",
			offset:      10,
			limit:       2,
			expectedLen: 0,
			wantErr:     false,
		},
		{
			name:        "negative offset",
			offset:      -1,
			limit:       2,
			expectedLen: 0,
			wantErr:     true,
		},
		{
			name:        "zero limit",
			offset:      0,
			limit:       0,
			expectedLen: 0,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := repo.List(ctx, tt.offset, tt.limit)

			if tt.wantErr {
				if err == nil {
					t.Errorf("List() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("List() unexpected error: %v", err)
				return
			}

			if len(result) != tt.expectedLen {
				t.Errorf("List() length = %v, want %v", len(result), tt.expectedLen)
			}
		})
	}
}

