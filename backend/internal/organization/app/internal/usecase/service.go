// Package usecase は、organization のユースケースをまとめる。
//
// 今は、ほかのコンテキスト（session）がトークンに入れる組織名を読むためのものだけを持つ。
// 組織の API は、この上に作る。import してよいのは port だけ。
package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/port"
)

// Service は organization のユースケース。
type Service struct{ names port.NameReader }

// NewService は Service を作る。
func NewService(names port.NameReader) *Service { return &Service{names: names} }

// Names は組織の名前を返す。組織がなければ nil。
func (s *Service) Names(ctx context.Context, id int64) (*port.Names, error) {
	return s.names.Names(ctx, id)
}
