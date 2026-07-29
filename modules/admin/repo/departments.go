package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/tabibumrs/tabibu-server/modules/admin/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

// ErrDepartmentNotFound is returned by UpdateDepartment/RetireDepartment
// when the target row doesn't exist or is already retired.
var ErrDepartmentNotFound = errors.New("admin: department not found")

// ErrDepartmentCodeTaken is returned by CreateDepartment/UpdateDepartment
// when code would otherwise violate the DB's UNIQUE(departments.code)
// constraint — checked up front so callers get a clean 409 via errors.Is
// instead of a raw constraint-violation 500.
var ErrDepartmentCodeTaken = errors.New("admin: department code already taken")

var departmentSortColumns = map[string]string{
	"display_order": "display_order",
	"name":          "name",
}

// ListDepartmentsFilters is ListDepartments' filter set.
type ListDepartmentsFilters struct {
	Query          string
	IncludeRetired bool
}

var ListDepartmentsSortOptions = []listquery.SortOption{
	{Field: "display_order", Type: listquery.FieldTypeInt, Label: "Display order"},
	{Field: "name", Type: listquery.FieldTypeString, Label: "Department name"},
}

var ListDepartmentsFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by name, code, or description"},
	{Field: "include_retired", Type: listquery.FieldTypeBool, Label: "Include retired departments (excluded by default)"},
}

// CreateDepartmentRequest holds the fields needed to create a department.
// ParentDepartmentID/DepartmentHeadID aren't included — hierarchy/headship
// assignment is a separate concern from this pass's scope.
type CreateDepartmentRequest struct {
	Name            string
	Code            string
	DepartmentGroup string
	Classification  string
	ContactPhone    string
	ContactEmail    string
	Description     string
	DisplayOrder    int
}

// UpdateDepartmentRequest carries a partial update — nil fields are left
// unchanged.
type UpdateDepartmentRequest struct {
	Name            *string
	Code            *string
	DepartmentGroup *string
	Classification  *string
	ContactPhone    *string
	ContactEmail    *string
	Description     *string
	DisplayOrder    *int
	IsActive        *bool
}

func (r *Repo) listDepartmentsQuery(filters ListDepartmentsFilters) *gorm.DB {
	q := r.db.Model(&models.Department{})
	if !filters.IncludeRetired {
		q = q.Where("retired = false")
	}
	if filters.Query != "" {
		like := "%" + strings.ToLower(filters.Query) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(code) LIKE ? OR LOWER(description) LIKE ?", like, like, like)
	}
	return q
}

// ListDepartments backs GET /admin/departments — a client app fetches this
// on startup (auth-only, no privilege check — see admin.go's routing
// comment) to render a "department" <select> anywhere one is needed.
func (r *Repo) ListDepartments(ctx context.Context, filters ListDepartmentsFilters, p listquery.Params) (listquery.Page[models.Department], error) {
	var total int64
	if err := r.listDepartmentsQuery(filters).WithContext(ctx).Count(&total).Error; err != nil {
		return listquery.Page[models.Department]{}, fmt.Errorf("admin: list departments: count: %w", err)
	}

	sortColumn := departmentSortColumns[p.Sort]
	var depts []models.Department
	err := r.listDepartmentsQuery(filters).WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&depts).Error
	if err != nil {
		return listquery.Page[models.Department]{}, fmt.Errorf("admin: list departments: %w", err)
	}
	return listquery.NewPage(depts, total, p, ListDepartmentsSortOptions, ListDepartmentsFilterOptions), nil
}

func (r *Repo) GetDepartment(ctx context.Context, id int64) (models.Department, error) {
	var d models.Department
	if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", id).First(&d).Error; err != nil {
		return models.Department{}, fmt.Errorf("admin: get department: %w", err)
	}
	return d, nil
}

func (r *Repo) departmentCodeExists(ctx context.Context, code string, excludeID int64) (bool, error) {
	q := r.db.WithContext(ctx).Model(&models.Department{}).Where("code = ?", code)
	if excludeID != 0 {
		q = q.Where("id != ?", excludeID)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, fmt.Errorf("admin: check department code: %w", err)
	}
	return count > 0, nil
}

func (r *Repo) CreateDepartment(ctx context.Context, claims auth.Claims, req CreateDepartmentRequest) (models.Department, error) {
	taken, err := r.departmentCodeExists(ctx, req.Code, 0)
	if err != nil {
		return models.Department{}, err
	}
	if taken {
		return models.Department{}, ErrDepartmentCodeTaken
	}

	dept := models.Department{
		Name:            req.Name,
		Code:            req.Code,
		DepartmentGroup: req.DepartmentGroup,
		DisplayOrder:    req.DisplayOrder,
		IsActive:        true,
		CreatedBy:       &claims.UserID,
	}
	if req.Classification != "" {
		dept.Classification = &req.Classification
	}
	if req.ContactPhone != "" {
		dept.ContactPhone = &req.ContactPhone
	}
	if req.ContactEmail != "" {
		dept.ContactEmail = &req.ContactEmail
	}
	if req.Description != "" {
		dept.Description = &req.Description
	}

	if err := r.db.WithContext(ctx).Create(&dept).Error; err != nil {
		return models.Department{}, fmt.Errorf("admin: create department: %w", err)
	}
	return dept, nil
}

func (r *Repo) UpdateDepartment(ctx context.Context, id int64, req UpdateDepartmentRequest) (models.Department, error) {
	if req.Code != nil {
		taken, err := r.departmentCodeExists(ctx, *req.Code, id)
		if err != nil {
			return models.Department{}, err
		}
		if taken {
			return models.Department{}, ErrDepartmentCodeTaken
		}
	}

	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Code != nil {
		updates["code"] = *req.Code
	}
	if req.DepartmentGroup != nil {
		updates["department_group"] = *req.DepartmentGroup
	}
	if req.Classification != nil {
		updates["classification"] = *req.Classification
	}
	if req.ContactPhone != nil {
		updates["contact_phone"] = *req.ContactPhone
	}
	if req.ContactEmail != nil {
		updates["contact_email"] = *req.ContactEmail
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.DisplayOrder != nil {
		updates["display_order"] = *req.DisplayOrder
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if len(updates) == 0 {
		return r.GetDepartment(ctx, id)
	}

	result := r.db.WithContext(ctx).Model(&models.Department{}).
		Where("id = ? AND retired = false", id).
		Updates(updates)
	if result.Error != nil {
		return models.Department{}, fmt.Errorf("admin: update department: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.Department{}, ErrDepartmentNotFound
	}
	return r.GetDepartment(ctx, id)
}

// RetireDepartment soft-deletes a department row. No retired_by/
// date_retired/retire_reason columns exist on this table (unlike
// users/roles), so this is a plain flag flip — RowsAffected == 0 means the
// row either doesn't exist or was already retired, both surfacing as
// ErrDepartmentNotFound rather than a generic success.
func (r *Repo) RetireDepartment(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Model(&models.Department{}).
		Where("id = ? AND retired = false", id).
		Update("retired", true)
	if result.Error != nil {
		return fmt.Errorf("admin: retire department: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrDepartmentNotFound
	}
	return nil
}
