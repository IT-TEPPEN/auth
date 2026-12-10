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
	q := app.UserQuery{IDs: ids, OnlyUnassigned: unassigned, Status: status}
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
	h.writeUsers(c, app.UserQuery{OrganizationID: &id})
}

func (h *Handler) writeUsers(c *gin.Context, q app.UserQuery) {
	users, err := h.svc.Users(c, q)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	out := make([]gin.H, 0, len(users))
	for _, u := range users {
		out = append(out, userResponse(u))
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) getUser(c *gin.Context) {
	id, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	u, err := h.svc.User(c, id)
	h.writeUser(c, http.StatusOK, u, err)
}

func (h *Handler) registerProfile(c *gin.Context) {
	in, ok := bindProfile(c)
	if !ok {
		return
	}
	u, err := h.svc.RegisterProfile(c, httpx.PrincipalOf(c), in)
	h.writeUser(c, http.StatusCreated, u, err)
}

func (h *Handler) updateProfile(c *gin.Context) {
	in, ok := bindProfile(c)
	if !ok {
		return
	}
	u, err := h.svc.UpdateProfile(c, httpx.PrincipalOf(c), in)
	h.writeUser(c, http.StatusOK, u, err)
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
	u, err := h.svc.SetAdmin(c, httpx.PrincipalOf(c), id, flag == 1)
	h.writeUser(c, http.StatusOK, u, err)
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
	u, err := h.svc.SetActive(c, httpx.PrincipalOf(c), id, active, force == "1")
	h.writeUser(c, http.StatusOK, u, err)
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
	u, err := h.svc.Delete(c, httpx.PrincipalOf(c), id, force == "1")
	h.writeUser(c, http.StatusOK, u, err)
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
	u, err := h.svc.AssignOrganization(c, httpx.PrincipalOf(c), *httpx.IntValue(body, "user_id"), orgID)
	h.writeUser(c, http.StatusCreated, u, err)
}

func (h *Handler) unassignMember(c *gin.Context) {
	if _, ok := httpx.PathInt(c, "id"); !ok {
		return
	}
	userID, ok := httpx.PathInt(c, "user_id")
	if !ok {
		return
	}
	if err := h.svc.UnassignOrganization(c, httpx.PrincipalOf(c), userID); err != nil {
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
