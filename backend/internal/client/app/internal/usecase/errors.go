package usecase

import "errors"

// httpapi maps these errors to HTTP responses.
var (
	ErrNotAllowedRegisterAPI  = errors.New("このアプリに API を作る権限がありません")
	ErrNotAllowedChangeAPI    = errors.New("この API を変える権限がありません")
	ErrNotAllowedReadApp      = errors.New("アプリを見る権限がありません")
	ErrNotAllowedChangeApp    = errors.New("アプリを変える権限がありません")
	ErrNotAllowedRequestGrant = errors.New("このアプリでスコープを申し込む権限がありません")
	ErrNotAllowedDecideGrant  = errors.New("この申し込みを許す・断る権限がありません")
	ErrNotAllowedRevokeGrant  = errors.New("この許可を取り消す権限がありません")
	ErrNotAllowedReadGrants   = errors.New("許可と申し込みを見る権限がありません")
	// ErrAccountNotFound: the account to make an owner does not exist or is deactivated.
	ErrAccountNotFound = errors.New("足すユーザーがいないか、無効です")
	// ErrNoActiveOwnerLeft: the change would leave only deactivated owners (ADR-026 §1, ADR-013).
	ErrNoActiveOwnerLeft = errors.New("有効な持ち主がいなくなるため外せません")
)
