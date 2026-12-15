// Package httpapi is the public entry point of the group context's HTTP layer.
package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/group/httpapi/internal/handler"
)

type (
	GroupsHandler  = handler.GroupsHandler
	GroupsUsecases = handler.GroupsUsecases
)

func NewGroupsHandler(usecases GroupsUsecases, requireSignIn gin.HandlerFunc) *GroupsHandler {
	return handler.NewGroupsHandler(usecases, requireSignIn)
}
