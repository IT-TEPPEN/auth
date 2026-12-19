package usecase

import "errors"

// httpapi maps these errors to HTTP responses.
var (
	// ErrGroupNotFound: the group to register in does not exist.
	ErrGroupNotFound          = errors.New("グループがありません")
	ErrNotAllowedRegisterItem = errors.New("このグループに秘密の項目を登録する権限がありません")
	ErrNotAllowedReadItem     = errors.New("秘密の項目を見る権限がありません")
)
