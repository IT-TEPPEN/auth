package usecase

import "errors"

// httpapi maps these errors to HTTP responses.
var (
	ErrNotAllowedRegisterAPI = errors.New("API を登録する権限がありません")
	ErrNotAllowedChangeAPI   = errors.New("API を変える権限がありません")
)
