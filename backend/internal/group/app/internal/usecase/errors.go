package usecase

import "errors"

// httpapi maps these errors to HTTP responses.
var (
	ErrNotAllowedReadGroup   = errors.New("グループを見る権限がありません")
	ErrNotAllowedChangeGroup = errors.New("グループを変える権限がありません")
	ErrNotAllowedDeleteGroup = errors.New("グループを消す権限がありません")
)
