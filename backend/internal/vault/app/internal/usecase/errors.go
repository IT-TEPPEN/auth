package usecase

import "errors"

// httpapi maps these errors to HTTP responses.
var (
	// ErrGroupNotFound: the group to register in does not exist.
	ErrGroupNotFound          = errors.New("グループがありません")
	ErrNotAllowedRegisterItem = errors.New("このグループに秘密の項目を登録する権限がありません")
	ErrNotAllowedReadItem     = errors.New("秘密の項目を見る権限がありません")
	// ErrNotAllowedReplaceSecret: only the group's members put a new version of the secret.
	ErrNotAllowedReplaceSecret = errors.New("秘密を差し替える権限がありません")
	// ErrNotAllowedChangeItem: only the group's managers change, suspend, resume or delete an item.
	ErrNotAllowedChangeItem = errors.New("秘密の項目を変える権限がありません")
)
