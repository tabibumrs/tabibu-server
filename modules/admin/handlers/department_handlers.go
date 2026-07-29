package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/admin/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type createDepartmentRequest struct {
	Name            string `json:"name"`
	Code            string `json:"code"`
	DepartmentGroup string `json:"department_group"`
	Classification  string `json:"classification"`
	ContactPhone    string `json:"contact_phone"`
	ContactEmail    string `json:"contact_email"`
	Description     string `json:"description"`
	DisplayOrder    int    `json:"display_order"`
}

// ListDepartments handles GET /admin/departments — auth-only, no privilege
// check (see admin.go's routing comment), since a client app fetches this
// on startup to render a "department" <select> anywhere one is needed.
func (h *Handler) ListDepartments(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"display_order", "name"}, "display_order", listquery.OrderAsc)
	if err != nil {
		return err
	}
	filters := repo.ListDepartmentsFilters{
		Query:          c.Query("query"),
		IncludeRetired: c.Query("include_retired") == "true",
	}
	page, err := h.repo.ListDepartments(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func (h *Handler) GetDepartment(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	dept, err := h.repo.GetDepartment(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeDepartmentNotFound)
	}
	return c.JSON(listquery.NewData(dept))
}

func (h *Handler) CreateDepartment(c *pine.Ctx) error {
	req := new(createDepartmentRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.Name == "" || req.Code == "" || req.DepartmentGroup == "" {
		return h.Error(c, apierr.CodeDepartmentFieldsRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	dept, err := h.repo.CreateDepartment(c.Context(), claims, repo.CreateDepartmentRequest{
		Name:            req.Name,
		Code:            req.Code,
		DepartmentGroup: req.DepartmentGroup,
		Classification:  req.Classification,
		ContactPhone:    req.ContactPhone,
		ContactEmail:    req.ContactEmail,
		Description:     req.Description,
		DisplayOrder:    req.DisplayOrder,
	})
	if err != nil {
		if errors.Is(err, repo.ErrDepartmentCodeTaken) {
			return h.Error(c, apierr.CodeDepartmentCodeTaken)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(dept)
}

type updateDepartmentRequest struct {
	Name            *string `json:"name"`
	Code            *string `json:"code"`
	DepartmentGroup *string `json:"department_group"`
	Classification  *string `json:"classification"`
	ContactPhone    *string `json:"contact_phone"`
	ContactEmail    *string `json:"contact_email"`
	Description     *string `json:"description"`
	DisplayOrder    *int    `json:"display_order"`
	IsActive        *bool   `json:"is_active"`
}

func (h *Handler) UpdateDepartment(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	req := new(updateDepartmentRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	dept, err := h.repo.UpdateDepartment(c.Context(), id, repo.UpdateDepartmentRequest{
		Name:            req.Name,
		Code:            req.Code,
		DepartmentGroup: req.DepartmentGroup,
		Classification:  req.Classification,
		ContactPhone:    req.ContactPhone,
		ContactEmail:    req.ContactEmail,
		Description:     req.Description,
		DisplayOrder:    req.DisplayOrder,
		IsActive:        req.IsActive,
	})
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrDepartmentNotFound):
			return h.Error(c, apierr.CodeDepartmentNotFound)
		case errors.Is(err, repo.ErrDepartmentCodeTaken):
			return h.Error(c, apierr.CodeDepartmentCodeTaken)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.JSON(dept)
}

// RetireDepartment handles DELETE /admin/departments/:id.
func (h *Handler) RetireDepartment(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if err := h.repo.RetireDepartment(c.Context(), id); err != nil {
		if errors.Is(err, repo.ErrDepartmentNotFound) {
			return h.Error(c, apierr.CodeDepartmentNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}
