// Package port は、organization のユースケースが使うポートをまとめる。実装は organization/infra。
package port

import "context"

// Names は組織の名前。
type Names struct {
	Name     string
	FullName string // 最上位からこの組織までの名前を空白でつないだもの（削除済みの組織なら空）
}

// NameReader は、組織の名前を読む。
type NameReader interface {
	// Names は組織の名前を返す。組織がなければ nil。
	Names(ctx context.Context, id int64) (*Names, error)
}
