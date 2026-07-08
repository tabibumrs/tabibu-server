package handlers

import (
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
)

type createRoleRequest struct {
	Name        string `json:"name"        pine:"required"`
	Group       string `json:"group"       pine:"required"`
	Description string `json:"description"`
}

func (h *Handler) CreateRole(c *pine.Ctx) error {
	req := new(createRoleRequest)
	if err := c.BindJSON(req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid request body"})
	}
	if req.Name == "" || req.Group == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "name and group are required"})
	}
	role, err := h.repo.CreateRole(c.Context(), req.Name, req.Group, req.Description)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(role)
}

func (h *Handler) ListRoles(c *pine.Ctx) error {
	roles, err := h.repo.ListRoles(c.Context())
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.JSON(roles)
}

func (h *Handler) GetRole(c *pine.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "valid role id is required"})
	}
	role, err := h.repo.GetRole(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(map[string]string{"error": "role not found"})
	}
	return c.JSON(role)
}
