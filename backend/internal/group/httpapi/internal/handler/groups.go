// Package handler serves the group context's endpoints.
package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/group/app"
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/group/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

type GroupsUsecases struct {
	ListGroupsUsecase  *app.ListGroupsUsecase
	GetGroupUsecase    *app.GetGroupUsecase
	CreateGroupUsecase *app.CreateGroupUsecase
	ChangeGroupUsecase *app.ChangeGroupUsecase
	DeleteGroupUsecase *app.DeleteGroupUsecase

	AddMemberUsecase     *app.AddMemberUsecase
	RemoveMemberUsecase  *app.RemoveMemberUsecase
	AddManagerUsecase    *app.AddManagerUsecase
	RemoveManagerUsecase *app.RemoveManagerUsecase

	AddSystemUserUsecase    *app.AddSystemUserUsecase
	RemoveSystemUserUsecase *app.RemoveSystemUserUsecase
}

// GroupsHandler serves groups under /api/v3/groups (ADR-022 §5).
type GroupsHandler struct {
	usecases      GroupsUsecases
	requireSignIn gin.HandlerFunc
}

func NewGroupsHandler(usecases GroupsUsecases, requireSignIn gin.HandlerFunc) *GroupsHandler {
	return &GroupsHandler{usecases: usecases, requireSignIn: requireSignIn}
}

func (h *GroupsHandler) RegisterV3(v3 *gin.RouterGroup) {
	groups := v3.Group("/groups", h.requireSignIn)
	groups.GET("", h.listGroups)
	groups.GET("/:id", h.getGroup)
	groups.POST("", h.createGroup)
	groups.PATCH("/:id", h.changeGroup)
	groups.DELETE("/:id", h.deleteGroup)
	groups.POST("/:id/members", h.addMember)
	groups.DELETE("/:id/members/:account_id", h.removeMember)
	groups.POST("/:id/managers", h.addManager)
	groups.DELETE("/:id/managers/:account_id", h.removeManager)
	groups.POST("/:id/system-users", h.addSystemUser)
	groups.DELETE("/:id/system-users/:system_user_id", h.removeSystemUser)
}

func (h *GroupsHandler) addMember(c *gin.Context) {
	if accountID, ok := accountInBody(c); ok {
		output, err := h.usecases.AddMemberUsecase.Run(c, app.AddMemberInput{Actor: httpx.PrincipalOf(c), GroupID: c.Param("id"), AccountID: accountID})
		respond(c, output.Group, err)
	}
}

func (h *GroupsHandler) removeMember(c *gin.Context) {
	output, err := h.usecases.RemoveMemberUsecase.Run(c, app.RemoveMemberInput{Actor: httpx.PrincipalOf(c), GroupID: c.Param("id"), AccountID: accountInPath(c)})
	respond(c, output.Group, err)
}

func (h *GroupsHandler) addManager(c *gin.Context) {
	if accountID, ok := accountInBody(c); ok {
		output, err := h.usecases.AddManagerUsecase.Run(c, app.AddManagerInput{Actor: httpx.PrincipalOf(c), GroupID: c.Param("id"), AccountID: accountID})
		respond(c, output.Group, err)
	}
}

func (h *GroupsHandler) removeManager(c *gin.Context) {
	output, err := h.usecases.RemoveManagerUsecase.Run(c, app.RemoveManagerInput{Actor: httpx.PrincipalOf(c), GroupID: c.Param("id"), AccountID: accountInPath(c)})
	respond(c, output.Group, err)
}

func (h *GroupsHandler) addSystemUser(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	systemUserID := body.String("system_user_id", true)
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.AddSystemUserUsecase.Run(c, app.AddSystemUserInput{Actor: httpx.PrincipalOf(c), GroupID: c.Param("id"), SystemUserID: systemUserID})
	respond(c, output.Group, err)
}

func (h *GroupsHandler) removeSystemUser(c *gin.Context) {
	output, err := h.usecases.RemoveSystemUserUsecase.Run(c, app.RemoveSystemUserInput{Actor: httpx.PrincipalOf(c), GroupID: c.Param("id"), SystemUserID: c.Param("system_user_id")})
	if err == nil && output.Group == nil {
		c.Status(http.StatusNoContent)
		return
	}
	respond(c, output.Group, err)
}

// accountInBody reads the account to add; false means the response is written.
func accountInBody(c *gin.Context) (int64, bool) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return 0, false
	}
	accountID := body.Int("account_id", true)
	return accountID, !body.Answered(c)
}

// accountInPath reads the account to take off; 0 (no account) when it is not a number, which the
// use cases answer as someone not in the group.
func accountInPath(c *gin.Context) int64 {
	accountID, err := strconv.ParseInt(c.Param("account_id"), 10, 64)
	if err != nil {
		return 0
	}
	return accountID
}

// respond answers a change with the group after it.
func respond(c *gin.Context, group *domain.Group, err error) {
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, groupBody(group))
}

func (h *GroupsHandler) listGroups(c *gin.Context) {
	output, err := h.usecases.ListGroupsUsecase.Run(c, app.ListGroupsInput{Actor: httpx.PrincipalOf(c)})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, len(output.Groups))
	for i, group := range output.Groups {
		items[i] = groupBody(group)
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *GroupsHandler) getGroup(c *gin.Context) {
	output, err := h.usecases.GetGroupUsecase.Run(c, app.GetGroupInput{Actor: httpx.PrincipalOf(c), GroupID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, groupBody(output.Group))
}

func (h *GroupsHandler) createGroup(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := domain.GroupInput{Name: body.String("name", true), Description: body.String("description", false)}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.CreateGroupUsecase.Run(c, app.CreateGroupInput{Actor: httpx.PrincipalOf(c), Group: in})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Header("Location", httpx.V3Prefix+"/groups/"+output.Group.ID().String())
	c.JSON(http.StatusCreated, groupBody(output.Group))
}

// changeGroup changes only the fields sent.
func (h *GroupsHandler) changeGroup(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.ChangeGroupInput{Actor: httpx.PrincipalOf(c), GroupID: c.Param("id"), Version: body.Int("version", true)}
	optional := func(name string) *string {
		if !body.Has(name) {
			return nil
		}
		s := body.String(name, true)
		return &s
	}
	in.Change.Name = optional("name")
	in.Change.Description = optional("description")
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.ChangeGroupUsecase.Run(c, in)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, groupBody(output.Group))
}

func (h *GroupsHandler) deleteGroup(c *gin.Context) {
	err := h.usecases.DeleteGroupUsecase.Run(c, app.DeleteGroupInput{Actor: httpx.PrincipalOf(c), GroupID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func groupBody(group *domain.Group) gin.H {
	ids := func(accounts []domain.AccountID) []int64 {
		out := make([]int64, len(accounts))
		for i, account := range accounts {
			out[i] = account.Int64()
		}
		return out
	}
	return gin.H{
		"id":          group.ID().String(),
		"name":        group.Name().String(),
		"description": group.Description().String(),
		// members (managers included) and managers: account IDs
		"members":      ids(group.Members()),
		"managers":     ids(group.Managers()),
		"system_users": systemUserIDs(group.SystemUsers()),
		"version":      group.Version(),
		"created_at":   httpx.Timestamp(group.CreatedAt()),
		"updated_at":   httpx.Timestamp(group.UpdatedAt()),
	}
}

func systemUserIDs(systemUsers []domain.SystemUserID) []string {
	out := make([]string, len(systemUsers))
	for i, id := range systemUsers {
		out[i] = id.String()
	}
	return out
}
