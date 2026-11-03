// Package app is the public entry point of the organization context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/usecase"
)

type (
	Names      = port.Names
	NameReader = port.NameReader
	Service    = usecase.Service
)

func NewService(names NameReader) *Service { return usecase.NewService(names) }
