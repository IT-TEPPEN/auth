package usecase

import "errors"

// httpapi maps these errors to HTTP responses.
var (
	ErrNotFound         = errors.New("組織が見つかりません")
	ErrNotAllowedAdd    = errors.New("組織の追加が許可されていません")
	ErrNotAllowedRemove = errors.New("組織の削除が許可されていません")
)
