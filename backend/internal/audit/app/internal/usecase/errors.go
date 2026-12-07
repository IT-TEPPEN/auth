package usecase

import "errors"

// httpapi maps these errors to HTTP responses.
var (
	ErrNotAllowedList   = errors.New("監査ログの閲覧が許可されていません")
	ErrNotAllowedExport = errors.New("監査ログの書き出しが許可されていません")
	ErrInvalidPeriod    = errors.New("期間の終わりが始まりより前です")
	ErrTooManyToExport  = errors.New("書き出す件数が多すぎます")
)
