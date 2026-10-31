package value

import "errors"

// ErrInvalidID は、正しくない ID（払い出されていない、0 以下）。
var ErrInvalidID = errors.New("ID が正しくありません")

// ID はアカウントの ID。リポジトリが払い出した、1 以上の値。
//
// Go では構造体のゼロ値（ID{}）を作れてしまうので、ID を受け取る側は IsZero で払い出し済みかを確かめる。
type ID struct{ value int64 }

// NewID は ID を確かめて作る（外から受け取った値に使う）。
func NewID(v int64) (ID, error) {
	if v <= 0 {
		return ID{}, ErrInvalidID
	}
	return ID{value: v}, nil
}

// RestoreID は、保存済みの値から ID を作り直す。値は確かめない。
// 呼んでよいのは、このコンテキストの domain と infra だけ（archtest で確かめる）。
func RestoreID(v int64) ID { return ID{value: v} }

// Int64 は値を返す。
func (id ID) Int64() int64 { return id.value }

// IsZero は、払い出されていない（ゼロ値の）ID か。
func (id ID) IsZero() bool { return id.value <= 0 }
