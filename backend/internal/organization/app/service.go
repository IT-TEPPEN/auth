// Package app は、organization コンテキスト（組織とメンバー）のユースケースをまとめる。
//
// 今は、ほかのコンテキスト（session）がトークンに入れる組織名を読むためのものだけを持つ。
// 組織の API は、この上に作る。
package app

import "context"

// Names は組織の名前。
type Names struct {
	Name     string
	FullName string // 最上位からこの組織までの名前を空白でつないだもの（削除済みの組織なら空）
}

// NameReader は、組織の名前を読む（infra が実装する）。
type NameReader interface {
	// Names は組織の名前を返す。組織がなければ nil。
	Names(ctx context.Context, id int64) (*Names, error)
}

// Service は organization のユースケース。
type Service struct{ names NameReader }

// NewService は Service を作る。
func NewService(names NameReader) *Service { return &Service{names: names} }

// Names は組織の名前を返す。組織がなければ nil。
func (s *Service) Names(ctx context.Context, id int64) (*Names, error) {
	return s.names.Names(ctx, id)
}
