package usecase

import "errors"

// httpapi maps these errors to HTTP responses.
var (
	ErrNotAllowedReadGroup   = errors.New("グループを見る権限がありません")
	ErrNotAllowedChangeGroup = errors.New("グループを変える権限がありません")
	ErrNotAllowedDeleteGroup = errors.New("グループを消す権限がありません")
	// ErrAccountNotFound: the account to add does not exist or is deactivated.
	ErrAccountNotFound = errors.New("足すユーザーがいないか、無効です")
	// ErrNoActiveManagerLeft: the change would leave only deactivated managers (ADR-022 §3).
	ErrNoActiveManagerLeft = errors.New("有効な管理者がいなくなるため外せません")
)
