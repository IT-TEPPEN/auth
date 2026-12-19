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
	// ErrNotAllowedAddSystemUser: a manager of the group who does not manage the system user.
	ErrNotAllowedAddSystemUser = errors.New("システムユーザーの管理者でないため、グループに入れられません")
	ErrSystemUserNotFound      = errors.New("システムユーザーがいないか、削除されています")
	// ErrGroupHasItems: the group still owns secret items, or is shared some (ADR-016 §4, §7).
	ErrGroupHasItems = errors.New("秘密の項目か、共有された項目が残っているグループは消せません")
)
