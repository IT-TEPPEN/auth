package usecase

import "errors"

// httpapi maps these errors to HTTP responses.
var (
	ErrNotAllowedAdd    = errors.New("サイトの追加が許可されていません")
	ErrNotAllowedDelete = errors.New("サイトの削除が許可されていません")
	ErrNotFound         = errors.New("サイトが見つかりません")
	ErrNotRegistered    = errors.New("登録されていないサイトです")
	// ErrPageUnavailable is returned by the PageReader port.
	ErrPageUnavailable = errors.New("サイトのページを取得できません")
)
