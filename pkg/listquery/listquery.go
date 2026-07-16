// Package listquery standardises pagination, sorting, and self-describing
// filter/sort metadata across every List* endpoint — one small package,
// typed against *pine.Ctx, no DB/business logic, sibling in spirit to
// pkg/apierr. See design.md's list-response convention section.
package listquery

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

const (
	DefaultPage    = 1
	DefaultPerPage = 20
	MaxPerPage     = 100 // ParseParams silently clamps a larger ?per_page= to this, never errors
)

// SortOrder is a typed asc/desc value. Kept in this package rather than
// pkg/enums — pkg/enums is reserved for actual PostgreSQL enum types
// (tabibu_schema.sql); SortOrder is an HTTP-layer concept with no DB column
// behind it. UnmarshalJSON follows the same lenient, case-insensitive
// pattern as pkg/enums types for consistency.
type SortOrder string

const (
	OrderAsc  SortOrder = "asc"
	OrderDesc SortOrder = "desc"
)

func (o SortOrder) valid() bool { return o == OrderAsc || o == OrderDesc }

func (o *SortOrder) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := SortOrder(strings.ToLower(strings.TrimSpace(raw)))
	if !v.valid() {
		return fmt.Errorf("invalid order %q: must be asc or desc", raw)
	}
	*o = v
	return nil
}

// Params is a validated page/per_page/sort/order request, ready to drive a
// repo query via Limit/Offset.
type Params struct {
	Page    int
	PerPage int
	Sort    string
	Order   SortOrder
}

func (p Params) Limit() int  { return p.PerPage }
func (p Params) Offset() int { return (p.Page - 1) * p.PerPage }

// ParseParams reads page/per_page/sort/order from the request's query
// string. sortable lists the public field names valid for ?sort= on this
// endpoint — the caller's own whitelist. Repo code must still map the
// validated Sort value to a concrete SQL column via a lookup (never format
// it directly into a query), even though it's already whitelisted here —
// belt and suspenders against injection.
//
// defaultSort/defaultOrder apply when the caller omits them. The returned
// error, when non-nil, is already an apierr-coded response written to c —
// callers just `return err` (matching the h.Error(...) call-site idiom).
//
// The validation itself lives in parseParams below, decoupled from *pine.Ctx
// so it's unit-testable directly — pine.Ctx has no public constructor, so a
// test outside this package/pine itself can't build one to exercise this
// through ParseParams.
func ParseParams(c *pine.Ctx, sortable []string, defaultSort string, defaultOrder SortOrder) (Params, error) {
	p, code := parseParams(c.Query("page"), c.Query("per_page"), c.Query("sort"), c.Query("order"), sortable, defaultSort, defaultOrder)
	if code != "" {
		return Params{}, apierr.Error(c, code)
	}
	return p, nil
}

// parseParams is ParseParams' pure validation logic. Returns a non-empty
// apierr.Code (never a bare error) on the first invalid input.
func parseParams(rawPage, rawPerPage, rawSort, rawOrder string, sortable []string, defaultSort string, defaultOrder SortOrder) (Params, apierr.Code) {
	page := DefaultPage
	if rawPage != "" {
		n, err := strconv.Atoi(rawPage)
		if err != nil || n < 1 {
			return Params{}, apierr.CodeInvalidPageParam
		}
		page = n
	}

	perPage := DefaultPerPage
	if rawPerPage != "" {
		n, err := strconv.Atoi(rawPerPage)
		if err != nil || n < 1 {
			return Params{}, apierr.CodeInvalidPerPageParam
		}
		perPage = n
	}
	if perPage > MaxPerPage {
		perPage = MaxPerPage
	}

	sort := defaultSort
	if rawSort != "" {
		if !slices.Contains(sortable, rawSort) {
			return Params{}, apierr.CodeInvalidSortField
		}
		sort = rawSort
	}

	order := defaultOrder
	if rawOrder != "" {
		v := SortOrder(strings.ToLower(rawOrder))
		if !v.valid() {
			return Params{}, apierr.CodeInvalidSortOrder
		}
		order = v
	}

	return Params{Page: page, PerPage: perPage, Sort: sort, Order: order}, ""
}

// FilterOption describes one filterable field for frontend UI generation —
// what a list endpoint declares is possible, not a value supplied by a caller.
type FilterOption struct {
	Field    string `json:"field"`
	Type     string `json:"type"` // "string" | "int" | "date" | "date_range" | "bool" | "enum" | "uuid"
	Label    string `json:"label"`
	EnumName string `json:"enum_name,omitempty"` // for type="enum" — key into GET /enums (pkg/enums.Catalog())
}

// SortOption describes one sortable field.
type SortOption struct {
	Field string `json:"field"`
	Label string `json:"label"`
}

// Meta is the pagination portion of a list response.
type Meta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// Options is the "options" key of the {data, options} response envelope —
// current pagination state plus what filters/sort fields this endpoint
// supports, so a frontend can render controls without hardcoding them.
type Options struct {
	Meta    Meta           `json:"meta"`
	Sort    []SortOption   `json:"sort_fields,omitempty"`
	Filters []FilterOption `json:"filters,omitempty"`
}

// Page is the full {data, options} response envelope every List* repo
// method returns — one generic type, never a per-endpoint wrapper struct.
type Page[T any] struct {
	Data    []T     `json:"data"`
	Options Options `json:"options"`
}

// NewPage builds a Page from a query result, the Params that produced it,
// and the endpoint's declared sort/filter options.
func NewPage[T any](data []T, total int64, p Params, sort []SortOption, filters []FilterOption) Page[T] {
	if data == nil {
		data = []T{}
	}
	totalPages := 1
	if p.PerPage > 0 {
		totalPages = max(int((total+int64(p.PerPage)-1)/int64(p.PerPage)), 1)
	}
	return Page[T]{
		Data: data,
		Options: Options{
			Meta:    Meta{Page: p.Page, PerPage: p.PerPage, Total: total, TotalPages: totalPages},
			Sort:    sort,
			Filters: filters,
		},
	}
}
