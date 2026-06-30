package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
)

type createUserRequest struct {
	PersonID     string `json:"person_id"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	RoleID       int    `json:"role_id"`
	DepartmentID int64  `json:"department_id"`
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

	user, err := h.repo.CreateUser(c.Context(), req.PersonID, req.Username, req.Password, req.RoleID, req.DepartmentID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(user)
}
