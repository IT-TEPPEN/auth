package usecase

import (
	"errors"

	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

// httpapi maps these errors to HTTP responses.
var (
	ErrNotAllowedAdd    = errors.New("サイトの追加が許可されていません")
	ErrNotAllowedDelete = errors.New("サイトの削除が許可されていません")
	ErrNotFound         = domain.ErrNotFound
	ErrNotRegistered    = errors.New("登録されていないサイトです")
	// ErrPageUnavailable is returned by the PageReader port.
	ErrPageUnavailable = errors.New("サイトのページを取得できません")
)
