package handlers

import (
	"errors"
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/admin/privileges"
	"github.com/tabibumrs/tabibu-server/modules/admin/repo"
	personsrepo "github.com/tabibumrs/tabibu-server/modules/persons/repo"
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

type createUserWithPersonRequest struct {
	GivenName    string    `json:"given_name"    pine:"required"`
	FamilyName   string    `json:"family_name"   pine:"required"`
	Salutation   string    `json:"salutation"`
	Sex          enums.Sex `json:"sex"           pine:"required"`
	Email        string    `json:"email"         pine:"required"`
	PrimaryPhone string    `json:"primary_phone"`
	Username     string    `json:"username"      pine:"required"`
	Password     string    `json:"password"      pine:"required"`
	RoleID       int       `json:"role_id"       pine:"required"`
	DepartmentID int64     `json:"department_id" pine:"required"`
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
		if errors.Is(err, repo.ErrUsernameTaken) {
			return h.Error(c, apierr.CodeUsernameTaken)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}

	if err := h.messaging.PublishUserCreated(c.Context(), user); err != nil {
		logger.Error(err.Error())
	}

	return c.Status(http.StatusCreated).JSON(user)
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
		switch {
		case errors.Is(err, repo.ErrUsernameTaken):
			return h.Error(c, apierr.CodeUsernameTaken)
		case errors.Is(err, repo.ErrEmailTaken):
			return h.Error(c, apierr.CodeEmailTaken)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}

	if err := h.messaging.PublishUserCreated(c.Context(), user); err != nil {
		logger.Error(err.Error())
	}

	return c.Status(http.StatusCreated).JSON(user)
}

// GetUser handles GET /admin/users/:id — looks the user up by id (default),
// or by ?by=username/?by=email against that same path value, so
// "GET /admin/users/jdoe?by=username" and
// "GET /admin/users/jane@x.com?by=email" reuse this one route/handler/repo
// method instead of three separate ones (mirrors how List<X> endpoints
// combine what used to be several routes into one plus query filters).
func (h *Handler) GetUser(c *pine.Ctx) error {
	key := c.Params("id")
	if key == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}

	filters := repo.GetUserFilters{}
	switch c.Query("by") {
	case "username":
		filters.Username = key
	case "email":
		filters.Email = key
	default:
		filters.ID = key
	}

	user, err := h.repo.GetUser(c.Context(), filters)
	if err != nil {
		if errors.Is(err, repo.ErrInvalidUserLookup) {
			return h.Error(c, apierr.CodeInternal, err)
		}
		return h.Error(c, apierr.CodeUserNotFound)
	}
	return c.JSON(listquery.NewData(user))
}

func (h *Handler) ListUsers(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"created_at", "username"}, "created_at", listquery.OrderDesc)
	if err != nil {
		return err
	}
	roleID := 0
	if r := c.Query("role"); r != "" {
		if n, err := listquery.ParseUintQuery(r); err == nil {
			roleID = n
		}
	}
	filters := repo.ListUsersFilters{
		Query:          c.Query("query"),
		RoleID:         roleID,
		IncludeRetired: c.Query("include_retired") == "true",
		PersonID:       c.Query("person_id"),
	}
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

	if user, err := h.repo.GetUser(c.Context(), repo.GetUserFilters{ID: id}); err != nil {
		logger.Error(err.Error())
	} else if err := h.messaging.PublishUserUpdated(c.Context(), user); err != nil {
		logger.Error(err.Error())
	}

	return c.JSON(map[string]string{"status": "ok"})
}

type updateUserRequest struct {
	Username     *string    `json:"username"`
	RoleID       *int       `json:"role_id"`
	DepartmentID *int64     `json:"department_id"`
	Specialty    *int       `json:"specialty"`
	GivenName    *string    `json:"given_name"`
	FamilyName   *string    `json:"family_name"`
	Salutation   *string    `json:"salutation"`
	Sex          *enums.Sex `json:"sex"`
	Email        *string    `json:"email"`
	PrimaryPhone *string    `json:"primary_phone"`
}

func (h *Handler) UpdateUser(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	claims, _ := middlewares.CurrentUser(c)

	isAdmin, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, privileges.ManageUsers)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	bypass := claims.IsSuperAdmin || isAdmin

	// Non-admin users may only update their own account.
	if !bypass && claims.UserID != id {
		return h.Error(c, apierr.CodeCannotUpdateOthersAccount)
	}

	req := new(updateUserRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	// Self-service edits may only touch username and most person fields —
	// role/department/specialty (privilege-affecting) and email
	// (person-level, admin-controlled) stay admin-only (ManageUsers), same
	// as ResetPassword restricting bypass to admins.
	if !bypass {
		req.RoleID = nil
		req.DepartmentID = nil
		req.Specialty = nil
		req.Email = nil
	}

	if req.Username != nil {
		if taken, err := h.repo.UsernameExists(c.Context(), *req.Username, id); err != nil {
			return h.Error(c, apierr.CodeInternal, err)
		} else if taken {
			return h.Error(c, apierr.CodeUsernameTaken)
		}
	}
	if req.Email != nil {
		if taken, err := h.repo.EmailExists(c.Context(), *req.Email, id); err != nil {
			return h.Error(c, apierr.CodeInternal, err)
		} else if taken {
			return h.Error(c, apierr.CodeEmailTaken)
		}
	}

	var personReq *personsrepo.UpdatePersonRequest
	if req.GivenName != nil || req.FamilyName != nil || req.Salutation != nil ||
		req.Sex != nil || req.Email != nil || req.PrimaryPhone != nil {
		personReq = &personsrepo.UpdatePersonRequest{
			GivenName:    req.GivenName,
			FamilyName:   req.FamilyName,
			Salutation:   req.Salutation,
			Sex:          req.Sex,
			Email:        req.Email,
			PrimaryPhone: req.PrimaryPhone,
		}
	}

	user, person, err := h.repo.UpdateUser(c.Context(), id, repo.UpdateUserRequest{
		Username:     req.Username,
		RoleID:       req.RoleID,
		DepartmentID: req.DepartmentID,
		Specialty:    req.Specialty,
		Person:       personReq,
	})
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrUserNotFound):
			return h.Error(c, apierr.CodeUserNotFound)
		case errors.Is(err, repo.ErrUsernameTaken):
			return h.Error(c, apierr.CodeUsernameTaken)
		case errors.Is(err, repo.ErrEmailTaken):
			return h.Error(c, apierr.CodeEmailTaken)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}

	if err := h.messaging.PublishUserUpdated(c.Context(), user); err != nil {
		logger.Error(err.Error())
	}

	return c.JSON(map[string]any{"user": user, "person": person})
}

// RetireUser follows the same Void<Entity> shape as
// modules/patients/handlers/delete_handlers.go's VoidPatient: reason comes
// from a query param (never a JSON body), retired_by is the acting admin.
func (h *Handler) RetireUser(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return h.Error(c, apierr.CodeUnauthenticated)
	}
	reason := c.Query("reason")

	if err := h.repo.RetireUser(c.Context(), id, claims.UserID, reason); err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return h.Error(c, apierr.CodeUserNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}

	if err := h.messaging.PublishUserRetired(c.Context(), id); err != nil {
		logger.Error(err.Error())
	}

	return c.SendStatus(http.StatusNoContent)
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

// CheckUsernameAvailable/CheckEmailAvailable back a self-service profile
// form's live availability check. Excluding the caller's own id by default
// means checking your own current username/email while editing your profile
// correctly reports itself as available, with no separate "exclude" param
// needed.
func (h *Handler) CheckUsernameAvailable(c *pine.Ctx) error {
	username := c.Query("username")
	if username == "" {
		return h.Error(c, apierr.CodeUsernameRequired)
	}
	claims, _ := middlewares.CurrentUser(c)
	taken, err := h.repo.UsernameExists(c.Context(), username, claims.UserID)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(map[string]bool{"available": !taken})
}

func (h *Handler) CheckEmailAvailable(c *pine.Ctx) error {
	email := c.Query("email")
	if email == "" {
		return h.Error(c, apierr.CodeEmailRequired)
	}
	claims, _ := middlewares.CurrentUser(c)
	taken, err := h.repo.EmailExists(c.Context(), email, claims.UserID)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(map[string]bool{"available": !taken})
}
