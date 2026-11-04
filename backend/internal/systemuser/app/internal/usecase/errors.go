package usecase

import "errors"

// httpapi maps these errors to HTTP responses.
var (
	// ErrNotFound: no such system user, or (for changes) it is deleted.
	ErrNotFound            = errors.New("システムユーザーが見つかりません")
	ErrNotAllowedUpdate    = errors.New("システムユーザーの更新が許可されていません")
	ErrNotAllowedDelete    = errors.New("システムユーザーの削除が許可されていません")
	ErrNotAllowedIssueKey  = errors.New("アクセスキーの作成が許可されていません")
	ErrNotAllowedRemoveKey = errors.New("アクセスキーの削除が許可されていません")
	ErrNotAllowedUpdateKey = errors.New("アクセスキーの更新が許可されていません")
)
