// Package entities contains domain entities for demonstration purposes.
// このパッケージはサンプル実装であり、実際のプロダクションコードではありません。
// This package is a sample implementation and not intended for production use.
// TODO: プロダクション準備時に削除すること / Remove when preparing for production

package entities

import (
	"testing"
	"time"
)

func TestNewUser(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		username string
		wantErr  bool
	}{
		{
			name:     "valid user",
			email:    "test@example.com",
			username: "testuser",
			wantErr:  false,
		},
		{
			name:     "empty email",
			email:    "",
			username: "testuser",
			wantErr:  true,
		},
		{
			name:     "empty username",
			email:    "test@example.com",
			username: "",
			wantErr:  true,
		},
		{
			name:     "empty email and username",
			email:    "",
			username: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := NewUser(tt.email, tt.username)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewUser() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("NewUser() unexpected error: %v", err)
				return
			}

			if user.Email != tt.email {
				t.Errorf("NewUser() email = %v, want %v", user.Email, tt.email)
			}

			if user.Username != tt.username {
				t.Errorf("NewUser() username = %v, want %v", user.Username, tt.username)
			}

			if user.CreatedAt.IsZero() {
				t.Error("NewUser() CreatedAt should not be zero")
			}

			if user.UpdatedAt.IsZero() {
				t.Error("NewUser() UpdatedAt should not be zero")
			}
		})
	}
}

func TestUser_UpdateEmail(t *testing.T) {
	user, err := NewUser("old@example.com", "testuser")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	originalUpdatedAt := user.UpdatedAt
	
	// Wait a small amount to ensure time difference
	time.Sleep(1 * time.Millisecond)

	tests := []struct {
		name     string
		newEmail string
		wantErr  bool
	}{
		{
			name:     "valid email update",
			newEmail: "new@example.com",
			wantErr:  false,
		},
		{
			name:     "empty email",
			newEmail: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := user.UpdateEmail(tt.newEmail)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UpdateEmail() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("UpdateEmail() unexpected error: %v", err)
				return
			}

			if user.Email != tt.newEmail {
				t.Errorf("UpdateEmail() email = %v, want %v", user.Email, tt.newEmail)
			}

			if !user.UpdatedAt.After(originalUpdatedAt) {
				t.Error("UpdateEmail() should update UpdatedAt timestamp")
			}
		})
	}
}

func TestUser_IsValid(t *testing.T) {
	tests := []struct {
		name    string
		user    *User
		wantErr bool
	}{
		{
			name: "valid user",
			user: &User{
				Email:    "test@example.com",
				Username: "testuser",
			},
			wantErr: false,
		},
		{
			name: "missing email",
			user: &User{
				Username: "testuser",
			},
			wantErr: true,
		},
		{
			name: "missing username",
			user: &User{
				Email: "test@example.com",
			},
			wantErr: true,
		},
		{
			name:    "missing both email and username",
			user:    &User{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.user.IsValid()

			if tt.wantErr {
				if err == nil {
					t.Errorf("IsValid() expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("IsValid() unexpected error: %v", err)
				}
			}
		})
	}
}