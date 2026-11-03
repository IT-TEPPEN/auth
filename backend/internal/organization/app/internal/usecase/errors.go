package usecase

import "errors"

// httpapi maps these errors to HTTP responses. A missing organization is domain.ErrNotFound.
var (
	ErrNotAllowedAdd    = errors.New("組織の追加が許可されていません")
	ErrNotAllowedRemove = errors.New("組織の削除が許可されていません")
)
