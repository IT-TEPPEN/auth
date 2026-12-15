// Package handler serves the group context's endpoints.
package handler

import (
	"context"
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
	groups.POST("/:id/members", h.added(h.usecases.AddMemberUsecase.Run))
	groups.DELETE("/:id/members/:account_id", h.removed(h.usecases.RemoveMemberUsecase.Run))
	groups.POST("/:id/managers", h.added(h.usecases.AddManagerUsecase.Run))
	groups.DELETE("/:id/managers/:account_id", h.removed(h.usecases.RemoveManagerUsecase.Run))
	groups.POST("/:id/system-users", h.addSystemUser)
	groups.DELETE("/:id/system-users/:system_user_id", h.removeSystemUser)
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
	h.changeSystemUsers(c, h.usecases.AddSystemUserUsecase.Run, systemUserID)
}

func (h *GroupsHandler) removeSystemUser(c *gin.Context) {
	h.changeSystemUsers(c, h.usecases.RemoveSystemUserUsecase.Run, c.Param("system_user_id"))
}

func (h *GroupsHandler) changeSystemUsers(c *gin.Context,
	run func(context.Context, app.SystemUsersInput) (app.SystemUsersOutput, error), systemUserID string) {
	output, err := run(c, app.SystemUsersInput{Actor: httpx.PrincipalOf(c), GroupID: c.Param("id"), SystemUserID: systemUserID})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, groupBody(output.Group))
}

type membershipRun func(context.Context, app.MembershipInput) (app.MembershipOutput, error)

// added serves a POST whose body names the account to add.
func (h *GroupsHandler) added(run membershipRun) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := httpx.ReadBody(c)
		if !ok {
			return
		}
		accountID := body.Int("account_id", true)
		if body.Answered(c) {
			return
		}
		h.changeMembership(c, run, accountID)
	}
}

// removed serves a DELETE whose path names the account to take off.
func (h *GroupsHandler) removed(run membershipRun) gin.HandlerFunc {
	return func(c *gin.Context) {
		accountID, err := strconv.ParseInt(c.Param("account_id"), 10, 64)
		if err != nil {
			accountID = 0 // no account: the use case answers that the person is not in the group
		}
		h.changeMembership(c, run, accountID)
	}
}

func (h *GroupsHandler) changeMembership(c *gin.Context, run membershipRun, accountID int64) {
	output, err := run(c, app.MembershipInput{Actor: httpx.PrincipalOf(c), GroupID: c.Param("id"), AccountID: accountID})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, groupBody(output.Group))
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
