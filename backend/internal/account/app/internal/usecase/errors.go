package usecase

import (
	"errors"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
)

// Use case errors. httpapi maps them to HTTP responses.
// Domain errors (*domain.ValidationError, domain.ErrDuplicateEmail, domain.ErrDuplicateEmployeeNum) are returned as is.
var (
	// ErrSignInFailed does not tell a wrong email, a wrong password and a locked account apart.
	ErrSignInFailed       = errors.New("メールアドレスもしくはパスワードが間違っています")
	ErrEmailNotRegistered = errors.New("メールアドレスは登録されていません")
	// ErrPasswordTokenNotFound also covers expired and used tokens.
	ErrPasswordTokenNotFound = errors.New("パスワード設定用のトークンがありません")
	ErrWrongCurrentPassword  = errors.New("パスワードが間違っています")
	ErrNotAllowedCreateUser  = errors.New("ユーザーの作成権限がありません")
	ErrAccountNotFound       = errors.New("アカウントがありません")
	// ErrUserNotFound: no account with that ID, or it has no profile yet.
	ErrUserNotFound = errors.New("ユーザーがありません")

	ErrNotAllowedSetAdmin   = errors.New("ユーザーの権限を変更する権限がありません")
	ErrCantSetOwnAdmin      = errors.New("自分の権限は変更できません")
	ErrNotAllowedAssign     = errors.New("組織に割り当てる権限がありません")
	ErrNotAllowedUnassign   = errors.New("組織の割り当てを解除する権限がありません")
	ErrOrganizationNotFound = errors.New("割り当て先の組織がありません")

	ErrNotAllowedSetActive = errors.New("ユーザーを無効にしたり有効に戻したりする権限がありません")
	ErrCantSetOwnActive    = errors.New("自分を無効にしたり有効に戻したりすることはできません")
	// ErrCantDeactivateAdmin: the startup admin (APP_ADMIN_EMAIL) always stays active, so that an admin remains.
	ErrCantDeactivateAdmin  = errors.New("起動時の管理者は無効にできません")
	ErrInvalidAccountStatus = errors.New("ユーザーの状態の指定が正しくありません")
	ErrNotAllowedDelete     = errors.New("ユーザーを削除する権限がありません")
	ErrCantDeleteSelf       = errors.New("自分を削除することはできません")
	// ErrCantDeleteAdmin: the startup admin (APP_ADMIN_EMAIL) always stays, so that an admin remains.
	ErrCantDeleteAdmin = errors.New("起動時の管理者は削除できません")
	ErrUserDeleted     = errors.New("削除したユーザーは変更できません")
	// ErrLeavesSystemUsersUnmanaged, ErrLeavesGroupsUnmanaged and ErrLeavesAppsUnowned come as
	// *LeavesUnmanagedError, which names them.
	ErrLeavesSystemUsersUnmanaged = errors.New("このユーザーだけが管理するシステムユーザーがあります")
	ErrLeavesGroupsUnmanaged      = errors.New("このユーザーだけが管理するグループがあります")
	ErrLeavesAppsUnowned          = errors.New("このユーザーだけが持ち主のアプリがあります")

	ErrNoVerificationCode       = errors.New("検証用コードがありません")
	ErrVerificationCodeMismatch = errors.New("検証用コードが違います")
	// ErrVerificationCodeReissued: too many mistakes, so a new code was sent.
	ErrVerificationCodeReissued = errors.New("検証用コードを作り直しました")
)

// LeavesUnmanagedError refuses to deactivate or delete the only active manager of system users
// (ADR-013 6) or of groups (ADR-022 §3), or the only active owner of apps (ADR-026 §1), unless
// forced. It names all of them at once, so that one confirmation covers them. It is
// ErrLeavesSystemUsersUnmanaged if it names system users, else ErrLeavesGroupsUnmanaged if it names
// groups, else ErrLeavesAppsUnowned.
type LeavesUnmanagedError struct {
	SystemUsers []port.SystemUserRef
	Groups      []port.GroupRef
	Apps        []port.AppRef
}

func (e *LeavesUnmanagedError) Error() string { return e.sentinel().Error() }

func (e *LeavesUnmanagedError) Is(target error) bool { return target == e.sentinel() }

func (e *LeavesUnmanagedError) sentinel() error {
	switch {
	case len(e.SystemUsers) > 0:
		return ErrLeavesSystemUsersUnmanaged
	case len(e.Groups) > 0:
		return ErrLeavesGroupsUnmanaged
	}
	return ErrLeavesAppsUnowned
}

// refuseUnmanaged is the one check of them all: nil when nothing is left unmanaged or when forced.
func refuseUnmanaged(systemUsers []port.SystemUserRef, groups []port.GroupRef, apps []port.AppRef, force bool) error {
	if force || (len(systemUsers) == 0 && len(groups) == 0 && len(apps) == 0) {
		return nil
	}
	return &LeavesUnmanagedError{SystemUsers: systemUsers, Groups: groups, Apps: apps}
}

func groupIDs(groups []port.GroupRef) []string {
	ids := make([]string, len(groups))
	for i, g := range groups {
		ids[i] = g.ID
	}
	return ids
}
