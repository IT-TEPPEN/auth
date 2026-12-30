package app

import "errors"

// httpapi maps these errors to HTTP responses.
var (
	ErrNotAllowedRegisterAPI = errors.New("このアプリに API を作る権限がありません")
	ErrNotAllowedChangeAPI   = errors.New("この API を変える権限がありません")
	// ErrNotAllowedApproveTokenGrantReceiver: also withdrawing it.
	ErrNotAllowedApproveTokenGrantReceiver = errors.New("一時トークンの受け手を承認する権限がありません")
	ErrNotAllowedReadApp                   = errors.New("アプリを見る権限がありません")
	ErrNotAllowedChangeApp                 = errors.New("アプリを変える権限がありません")
	ErrNotAllowedRequestGrant              = errors.New("このアプリでスコープを申し込む権限がありません")
	ErrNotAllowedDecideGrant               = errors.New("この申し込みを許す・断る権限がありません")
	ErrNotAllowedRevokeGrant               = errors.New("この許可を取り消す権限がありません")
	ErrNotAllowedReadGrants                = errors.New("許可と申し込みを見る権限がありません")
	// ErrNotAllowedStopApp: also resuming; both are for administrators only (ADR-026 §4).
	ErrNotAllowedStopApp    = errors.New("アプリを止めたり、再開したりする権限がありません")
	ErrNotAllowedApproveApp = errors.New("アプリを承認する権限がありません")
	// ErrNotAllowedRequestApproval: only an owner requests it (ADR-026 §8), not an administrator, who
	// decides on it.
	ErrNotAllowedRequestApproval      = errors.New("アプリの承認を申し込む権限がありません")
	ErrNotAllowedReadApprovalRequests = errors.New("承認の申し込みを見る権限がありません")
	ErrNotAllowedChangeSSO            = errors.New("このアプリの SSO の設定を変える権限がありません")
	// ErrInvalidClientAssertion: the JWT an app signed to prove itself does not hold (RFC 7523).
	ErrInvalidClientAssertion = errors.New("アプリの署名を確かめられません")
	// ErrAppKeyNotFetched: the app does not publish a key an app may use under its URL (ADR-026 §8).
	ErrAppKeyNotFetched = errors.New("アプリの URL から公開鍵を取れません")
	// ErrPastedKeyOfAppWithURL: someone could have an owner paste a key that is not the app's.
	ErrPastedKeyOfAppWithURL = errors.New("URL のあるアプリの公開鍵は貼れません")
	// ErrAccountNotFound: the account to make an owner does not exist or is deactivated.
	ErrAccountNotFound = errors.New("足すユーザーがいないか、無効です")
	// ErrNoActiveOwnerLeft: the change would leave only deactivated owners (ADR-026 §1, ADR-013).
	ErrNoActiveOwnerLeft = errors.New("有効な持ち主がいなくなるため外せません")
)
