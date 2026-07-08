package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/middlewares"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/privileges"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/repo"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/enums"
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
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid request body"})
	}
	if req.PersonID == "" || req.Username == "" || req.Password == "" || req.RoleID == 0 {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "person_id, username, password and role_id are required"})
	}

	claims, _ := middlewares.CurrentUser(c)
	user, err := h.repo.CreateUser(c.Context(), claims, req.PersonID, req.Username, req.Password, req.RoleID, req.DepartmentID)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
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
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid request body"})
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
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(user)
}

func (h *Handler) GetUser(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "id is required"})
	}
	user, err := h.repo.GetUser(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(map[string]string{"error": "user not found"})
	}
	return c.JSON(user)
}

func (h *Handler) GetUserByEmail(c *pine.Ctx) error {
	email := c.Params("email")
	if email == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "email is required"})
	}
	user, err := h.repo.GetUserByEmail(c.Context(), email)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(map[string]string{"error": "user not found"})
	}
	return c.JSON(user)
}

func (h *Handler) ListUsers(c *pine.Ctx) error {
	query := c.Query("query")
	roleID := 0
	if r := c.Query("role"); r != "" {
		if n, err := parseInt(r); err == nil {
			roleID = n
		}
	}
	users, err := h.repo.ListUsers(c.Context(), query, roleID)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.JSON(users)
}

type resetPasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password" pine:"required"`
}

func (h *Handler) ResetPassword(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "id is required"})
	}
	claims, _ := middlewares.CurrentUser(c)

	isAdmin, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, privileges.ManageUsers)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}

	bypass := claims.IsSuperAdmin || isAdmin

	// Non-admin users may only reset their own password.
	if !bypass && claims.UserID != id {
		return c.Status(http.StatusForbidden).JSON(map[string]string{"error": "cannot reset another user's password"})
	}

	req := new(resetPasswordRequest)
	if err := c.BindJSON(req); err != nil || req.NewPassword == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "new_password is required"})
	}
	if !bypass && req.CurrentPassword == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "current_password is required"})
	}

	if err := h.repo.ResetPassword(c.Context(), id, req.CurrentPassword, req.NewPassword, bypass); err != nil {
		logger.Error(err.Error())
		if strings.Contains(err.Error(), "current password is incorrect") {
			return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "current password is incorrect"})
		}
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.JSON(map[string]string{"status": "ok"})
}

type setActiveRequest struct {
	Active bool `json:"active"`
}

func (h *Handler) SetUserActive(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "id is required"})
	}
	req := new(setActiveRequest)
	if err := c.BindJSON(req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid request body"})
	}
	if err := h.repo.SetUserActive(c.Context(), id, req.Active); err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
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
