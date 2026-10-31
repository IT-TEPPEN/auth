package model

import "errors"

// 一意であるべき値の重複（リポジトリが返す）
var (
	ErrDuplicateEmail       = errors.New("メールアドレスはすでに登録されています")
	ErrDuplicateEmployeeNum = errors.New("社員番号はすでに登録されています")
)

// ErrProfileExists は、ユーザー情報をすでに持つアカウントに、ユーザー情報を加えようとしたこと。
var ErrProfileExists = errors.New("ユーザー情報はすでに登録されています")
