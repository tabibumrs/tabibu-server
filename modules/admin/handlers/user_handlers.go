package handlers

import (
	"fmt"
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/admin/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type createUserRequest struct {
	PersonID     string `json:"person_id"     pine:"required"`
	Username     string `json:"username"      pine:"required"`
	Password     string `json:"password"      pine:"required"`
	RoleID       int    `json:"role_id"       pine:"required"`
	DepartmentID int64  `json:"department_id" pine:"required"`
}

// CreateUser takes an existing personID — creating the underlying person is
// the persons module's job.
func (h *Handler) CreateUser(c *pine.Ctx) error {
	req := new(createUserRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.PersonID == "" || req.Username == "" || req.Password == "" || req.RoleID == 0 {
		return h.Error(c, apierr.CodeUserFieldsRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	user, err := h.repo.CreateUser(c.Context(), claims, req.PersonID, req.Username, req.Password, req.RoleID, req.DepartmentID)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(user)
}

type createUserWithPersonRequest struct {
	GivenName    string    `json:"given_name"    pine:"required"`
	FamilyName   string    `json:"family_name"   pine:"required"`
	Salutation   string    `json:"salutation"`
	Sex          enums.Sex `json:"sex"           pine:"required"`
	Email        string    `json:"email"`
	PrimaryPhone string    `json:"primary_phone"`
	Username     string    `json:"username"      pine:"required"`
	Password     string    `json:"password"      pine:"required"`
	RoleID       int       `json:"role_id"       pine:"required"`
	DepartmentID int64     `json:"department_id" pine:"required"`
}

func (h *Handler) CreateUserWithPerson(c *pine.Ctx) error {
	req := new(createUserWithPersonRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	claims, _ := middlewares.CurrentUser(c)
	user, err := h.repo.CreateUserWithPerson(c.Context(), claims, repo.CreateUserWithPersonRequest{
		GivenName:    req.GivenName,
		FamilyName:   req.FamilyName,
		Salutation:   req.Salutation,
		Sex:          req.Sex,
		Email:        req.Email,
		PrimaryPhone: req.PrimaryPhone,
		Username:     req.Username,
		Password:     req.Password,
		RoleID:       req.RoleID,
		DepartmentID: req.DepartmentID,
	})
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(user)
}

func (h *Handler) GetUser(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	user, err := h.repo.GetUser(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeUserNotFound)
	}
	return c.JSON(user)
}

func (h *Handler) GetUserByEmail(c *pine.Ctx) error {
	email := c.Params("email")
	if email == "" {
		return h.Error(c, apierr.CodeEmailRequired)
	}
	user, err := h.repo.GetUserByEmail(c.Context(), email)
	if err != nil {
		return h.Error(c, apierr.CodeUserNotFound)
	}
	return c.JSON(user)
}

func (h *Handler) GetUserByUsername(c *pine.Ctx) error {
	username := c.Params("username")
	if username == "" {
		return h.Error(c, apierr.CodeUsernameRequired)
	}
	user, err := h.repo.GetUserByUsername(c.Context(), username)
	if err != nil {
		return h.Error(c, apierr.CodeUserNotFound)
	}
	return c.JSON(user)
}

func (h *Handler) ListUsers(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"created_at", "username"}, "created_at", listquery.OrderDesc)
	if err != nil {
		return err
	}
	roleID := 0
	if r := c.Query("role"); r != "" {
		if n, err := parseInt(r); err == nil {
			roleID = n
		}
	}
	filters := repo.ListUsersFilters{Query: c.Query("query"), RoleID: roleID}
	page, err := h.repo.ListUsers(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

type setActiveRequest struct {
	Active bool `json:"active"`
}

func (h *Handler) SetUserActive(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	req := new(setActiveRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if err := h.repo.SetUserActive(c.Context(), id, req.Active); err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(map[string]string{"status": "ok"})
}

// UnlockUser clears an account's failed-login counter and lockout — the
// admin-driven counterpart to the automatic lockout applied by
// repo.Authenticate. A locked-out user cannot unlock themselves by
// definition, so this is always an admin/API-key action, never self-service.
func (h *Handler) UnlockUser(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if err := h.repo.ResetLoginFailures(c.Context(), id); err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(map[string]string{"status": "ok"})
}

func parseInt(s string) (int, error) {
	n := 0
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0, fmt.Errorf("not an integer")
		}
		n = n*10 + int(ch-'0')
	}
	return n, nil
}
