package app

import "errors"

// httpapi maps these errors to HTTP responses.
var (
	// ErrGroupNotFound: the group to register in, or to share with, does not exist.
	ErrGroupNotFound          = errors.New("グループがありません")
	ErrNotAllowedRegisterItem = errors.New("このグループに秘密の項目を登録する権限がありません")
	ErrNotAllowedReadItem     = errors.New("秘密の項目を見る権限がありません")
	// ErrNotAllowedReplaceSecret: only the group's members put a new version of the secret.
	ErrNotAllowedReplaceSecret = errors.New("秘密を差し替える権限がありません")
	// ErrNotRotated: the secret was not replaced downstream, or it is not known whether it was; the
	// audit log and the log say why. Rotating again goes on from where it stopped.
	ErrNotRotated = errors.New("秘密を入れ替えられませんでした")
	// ErrNotAllowedChangeItem: only the group's managers change, suspend, resume or delete an item.
	ErrNotAllowedChangeItem = errors.New("秘密の項目を変える権限がありません")
	// ErrNotAllowedShareItem: only the owning group's managers share an item.
	ErrNotAllowedShareItem = errors.New("秘密の項目を共有する権限がありません")
	// ErrNotAllowedUnshareItem: only the managers of the owning group or of the group it is shared
	// with remove a share.
	ErrNotAllowedUnshareItem = errors.New("この共有を外す権限がありません")
	// ErrNotAllowedTakeOut: only the system users of the owning group, and of the groups it is
	// shared with until a time not yet past, take out an item (ADR-016 §7, §8).
	ErrNotAllowedTakeOut = errors.New("この秘密を取り出す権限がありません")
	// ErrNotAllowedTakeOutSuspended: a suspended item is not used.
	ErrNotAllowedTakeOutSuspended = errors.New("停止中の秘密の項目は取り出せません")
)
