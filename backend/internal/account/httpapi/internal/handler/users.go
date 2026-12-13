package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

// registerUsers serves /api/users and the membership routes under /api/organizations,
// which change the users' profiles. As in the Python version, reading needs no sign-in.
func (h *Handler) registerUsers(api *gin.RouterGroup) {
	api.GET("/users", h.listUsers)
	api.POST("/users", h.guards.RequireSignIn, h.registerProfile)
	api.PATCH("/users", h.guards.RequireSignIn, h.updateProfile)
	api.GET("/users/:id", h.getUser)
	api.PATCH("/users/:id/admin/:is_admin", h.guards.RequireSignIn, h.setAdmin)
	api.PATCH("/users/:id/active/:is_active", h.guards.RequireSignIn, h.setActive)
	api.DELETE("/users/:id", h.guards.RequireSignIn, h.deleteUser)

	api.GET("/organizations/:id/members", h.listMembers)
	api.POST("/organizations/:id/members", h.guards.RequireSignIn, h.assignMember)
	api.DELETE("/organizations/:id/members/:user_id", h.guards.RequireSignIn, h.unassignMember)
}

func (h *Handler) listUsers(c *gin.Context) {
	ids, ok := httpx.QueryInts(c, "user_id")
	if !ok {
		return
	}
	unassigned, ok := httpx.QueryBool(c, "only_before_assign")
	if !ok {
		return
	}
	status, ok := httpx.QueryChoice(c, "status", "active", "active", "deactivated", "deleted")
	if !ok {
		return
	}
	q := app.ListUsersInput{IDs: ids, OnlyUnassigned: unassigned, Status: status}
	if email, ok := c.GetQuery("email"); ok {
		q.Email = &email
	}
	h.writeUsers(c, q)
}

func (h *Handler) listMembers(c *gin.Context) {
	id, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	h.writeUsers(c, app.ListUsersInput{OrganizationID: &id})
}

func (h *Handler) writeUsers(c *gin.Context, input app.ListUsersInput) {
	output, err := h.usecases.ListUsersUsecase.Run(c, input)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	out := make([]gin.H, 0, len(output.Users))
	for _, u := range output.Users {
		out = append(out, userResponse(u))
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) getUser(c *gin.Context) {
	id, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	output, err := h.usecases.GetUserUsecase.Run(c, app.GetUserInput{UserID: id})
	h.writeUser(c, http.StatusOK, output.User, err)
}

func (h *Handler) registerProfile(c *gin.Context) {
	in, ok := bindProfile(c)
	if !ok {
		return
	}
	output, err := h.usecases.RegisterProfileUsecase.Run(c, app.RegisterProfileInput{Actor: httpx.PrincipalOf(c), Profile: in})
	h.writeUser(c, http.StatusCreated, output.User, err)
}

func (h *Handler) updateProfile(c *gin.Context) {
	in, ok := bindProfile(c)
	if !ok {
		return
	}
	output, err := h.usecases.UpdateProfileUsecase.Run(c, app.UpdateProfileInput{Actor: httpx.PrincipalOf(c), Profile: in})
	h.writeUser(c, http.StatusOK, output.User, err)
}

func (h *Handler) setAdmin(c *gin.Context) {
	id, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	flag, ok := httpx.PathInt(c, "is_admin")
	if !ok {
		return
	}
	output, err := h.usecases.SetAdminUsecase.Run(c, app.SetAdminInput{Actor: httpx.PrincipalOf(c), UserID: id, Admin: flag == 1})
	h.writeUser(c, http.StatusOK, output.User, err)
}

func (h *Handler) setActive(c *gin.Context) {
	id, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	active, ok := httpx.PathFlag(c, "is_active")
	if !ok {
		return
	}
	// force=1 also deactivates the system users that only this user manages (ADR-013 6).
	force, ok := httpx.QueryChoice(c, "force", "0", "0", "1")
	if !ok {
		return
	}
	out, err := h.usecases.SetUserActiveUsecase.Run(c, app.SetUserActiveInput{
		Actor: httpx.PrincipalOf(c), UserID: id, Active: active, Force: force == "1",
	})
	h.writeUser(c, http.StatusOK, out.User, err)
}

// deleteUser answers with the deleted user, whose detail stays readable (ADR-013).
func (h *Handler) deleteUser(c *gin.Context) {
	id, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	// force=1 also deletes the system users that only this user manages (ADR-013 6).
	force, ok := httpx.QueryChoice(c, "force", "0", "0", "1")
	if !ok {
		return
	}
	out, err := h.usecases.DeleteUserUsecase.Run(c, app.DeleteUserInput{Actor: httpx.PrincipalOf(c), UserID: id, Force: force == "1"})
	h.writeUser(c, http.StatusOK, out.User, err)
}

func (h *Handler) assignMember(c *gin.Context) {
	orgID, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	body, ok := httpx.BindBody(c, httpx.Field{Name: "user_id", Required: true, Int: true})
	if !ok {
		return
	}
	output, err := h.usecases.AssignOrganizationUsecase.Run(c, app.AssignOrganizationInput{
		Actor: httpx.PrincipalOf(c), UserID: *httpx.IntValue(body, "user_id"), OrganizationID: orgID,
	})
	h.writeUser(c, http.StatusCreated, output.User, err)
}

func (h *Handler) unassignMember(c *gin.Context) {
	if _, ok := httpx.PathInt(c, "id"); !ok {
		return
	}
	userID, ok := httpx.PathInt(c, "user_id")
	if !ok {
		return
	}
	err := h.usecases.UnassignOrganizationUsecase.Run(c, app.UnassignOrganizationInput{Actor: httpx.PrincipalOf(c), UserID: userID})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) writeUser(c *gin.Context, status int, u app.User, err error) {
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(status, userResponse(u))
}

// bindProfile reads UserSchema.CreateMinimum of the Python version.
func bindProfile(c *gin.Context) (app.ProfileInput, bool) {
	body, ok := httpx.BindBody(c,
		httpx.Field{Name: "employee_num", Required: true}, httpx.Field{Name: "last_name", Required: true},
		httpx.Field{Name: "first_name", Required: true}, httpx.Field{Name: "phs_number", Nullable: true})
	if !ok {
		return app.ProfileInput{}, false
	}
	return app.ProfileInput{
		EmployeeNum: body["employee_num"], LastName: body["last_name"],
		FirstName: body["first_name"], PhsNumber: body["phs_number"],
	}, true
}

// userResponse matches UserSchema.Read in the Python version, plus status (ADR-013).
func userResponse(u app.User) gin.H {
	a := u.Account
	p := a.Profile()
	var phs *string
	if v := p.PhsNumber(); v != nil {
		s := v.String()
		phs = &s
	}
	var orgID *int64
	if v := p.OrganizationID(); v != nil {
		id := v.Int64()
		orgID = &id
	}
	return gin.H{
		"id":                a.ID().Int64(),
		"email":             a.Email().String(),
		"employee_num":      p.EmployeeNum().String(),
		"name":              p.LastName().String() + " " + p.FirstName().String(),
		"last_name":         p.LastName().String(),
		"first_name":        p.FirstName().String(),
		"phs_number":        phs,
		"is_admin":          a.IsAdmin(),
		"organization_id":   orgID,
		"organization_name": u.OrganizationName,
		"status":            a.Status().String(),
	}
}
