package usecase

import (
	"errors"

	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// httpapi maps these errors to HTTP responses.
var (
	// ErrNotFound: no such system user, or (for changes) it is deleted.
	ErrNotFound            = domain.ErrNotFound
	ErrNotAllowedUpdate    = errors.New("システムユーザーの更新が許可されていません")
	ErrNotAllowedDelete    = errors.New("システムユーザーの削除が許可されていません")
	ErrNotAllowedIssueKey  = errors.New("アクセスキーの作成が許可されていません")
	ErrNotAllowedRemoveKey = errors.New("アクセスキーの削除が許可されていません")
	ErrNotAllowedUpdateKey = errors.New("アクセスキーの更新が許可されていません")
	// ErrManagerNotFound: the account to add as a manager does not exist or is deactivated.
	ErrManagerNotFound = errors.New("管理者に足すユーザーがいないか、無効です")
	// ErrNoActiveManagerLeft: removing the manager would leave only deactivated ones (ADR-013).
	ErrNoActiveManagerLeft = errors.New("有効な管理者がいなくなるため外せません")
)
