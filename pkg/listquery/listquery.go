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

// ParseUintQuery parses s as a non-negative integer, rejecting any
// non-digit character (including a leading sign) — stricter than
// strconv.Atoi, which is exactly the point for query-string filters like
// ?role=3 or ?class_id=7 where a negative id is never meaningful.
func ParseUintQuery(s string) (int, error) {
	n := 0
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0, fmt.Errorf("not an integer")
		}
		n = n*10 + int(ch-'0')
	}
	return n, nil
}

// SortOrder is a typed asc/desc value, kept here rather than pkg/enums since
// it's an HTTP-layer concept with no DB column behind it (pkg/enums is only
// for actual Postgres enum types).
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

// OrderClause resolves p.Sort through columns (a repo's own whitelist
// mapping ?sort= values to real SQL column names) and returns a ready
// "<column> <asc|desc>" fragment for GORM's Order(...). Falls back to
// fallbackColumn/OrderDesc when p.Sort misses columns or p.Order is unset —
// which otherwise never happens for a Params built via ParseParams, but
// does for one built by hand (e.g. a repo method calling another module's
// List* directly, bypassing the HTTP layer entirely). Without this,
// `columns[p.Sort] + " " + string(p.Order)` evaluates to a bare space when
// both are empty, which GORM's Order(string) treats as a non-empty raw
// column and writes verbatim — producing "ORDER BY  LIMIT ..." with no
// column name, which Postgres rejects as a syntax error at "LIMIT".
func (p Params) OrderClause(columns map[string]string, fallbackColumn string) string {
	col, ok := columns[p.Sort]
	if !ok || col == "" {
		col = fallbackColumn
	}
	order := p.Order
	if !order.valid() {
		order = OrderDesc
	}
	return col + " " + string(order)
}

// ParseParams reads page/per_page/sort/order from the request's query
// string; sortable is the caller's whitelist of valid ?sort= values. Repo
// code must still map Sort to a SQL column via lookup, never format it
// directly, even though it's already whitelisted — belt and suspenders
// against injection. The returned error, when non-nil, is already an
// apierr-coded response written to c — callers just `return err`.
//
// Validation lives in parseParams below, decoupled from *pine.Ctx (which
// has no public constructor) so it's unit-testable directly.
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

// FieldType is the closed vocabulary FilterOption.Type/SortOption.Type draw
// from — declared here, not pkg/enums, since it describes UI metadata, not
// a Postgres enum column.
type FieldType string

const (
	FieldTypeString    FieldType = "string"
	FieldTypeInt       FieldType = "int"
	FieldTypeDate      FieldType = "date"
	FieldTypeDateRange FieldType = "date_range" // FilterOption only — a sort has no meaningful "range"
	FieldTypeBool      FieldType = "bool"
	FieldTypeEnum      FieldType = "enum" // pair with EnumName — key into GET /enums (pkg/enums.Catalog())
	FieldTypeUUID      FieldType = "uuid"
)

// FilterOption describes one filterable field for frontend UI generation —
// what a list endpoint declares is possible, not a value supplied by a caller.
type FilterOption struct {
	Field    string    `json:"field"`
	Type     FieldType `json:"type"`
	Label    string    `json:"label"`
	EnumName string    `json:"enum_name,omitempty"` // for Type: FieldTypeEnum
}

// SortOption describes one sortable field for frontend UI generation — same
// FieldType vocabulary as FilterOption.Type, minus FieldTypeDateRange
// (sorting by a range isn't meaningful).
type SortOption struct {
	Field string    `json:"field"`
	Type  FieldType `json:"type"`
	Label string    `json:"label"`
}

// TableNamer is implemented by every domain model (design.md §7's GORM
// `TableName() string` convention). NewPage/NewData use it to
// auto-populate ResourceTable so it can never drift from hand-typed names;
// a struct embedding a domain model gets it for free via method promotion.
type TableNamer interface {
	TableName() string
}

// resourceTableOf returns v's GORM table name when v implements
// TableNamer, or "" otherwise — e.g. a computed/aggregate response (a
// vitals summary, a capability list) with no single backing table row to
// name.
func resourceTableOf[T any](v T) string {
	if tn, ok := any(v).(TableNamer); ok {
		return tn.TableName()
	}
	return ""
}

// Meta is a list response's metadata: pagination state plus ResourceTable
// (the GORM table each row belongs to, e.g. "patients") — a client passes
// it to POST /admin/resources/:table/:id/restrict. Empty for endpoints with
// no single backing table.
type Meta struct {
	Page          int    `json:"page"`
	PerPage       int    `json:"per_page"`
	Total         int64  `json:"total"`
	TotalPages    int    `json:"total_pages"`
	ResourceTable string `json:"resource_table,omitempty"`
}

// Options is the "options" key of the {data, options} response envelope —
// current pagination state plus what filters/sort fields this endpoint
// supports, so a frontend can render controls without hardcoding them.
type Options struct {
	Meta     Meta            `json:"meta"`
	Sort     []SortOption    `json:"sort_fields,omitempty"`
	Filters  []FilterOption  `json:"filters,omitempty"`
	Includes []IncludeOption `json:"includes,omitempty"`
}

// Page is the full {data, options} response envelope every List* repo
// method returns. Included is set separately by ?include= handlers
// (include.go), never by NewPage, so existing callers are unaffected.
type Page[T any] struct {
	Data     []T                       `json:"data"`
	Options  Options                   `json:"options"`
	Included map[string]map[string]any `json:"included,omitempty"`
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
	var zero T
	return Page[T]{
		Data: data,
		Options: Options{
			Meta:    Meta{Page: p.Page, PerPage: p.PerPage, Total: total, TotalPages: totalPages, ResourceTable: resourceTableOf(zero)},
			Sort:    sort,
			Filters: filters,
		},
	}
}

// DataMeta is the metadata portion of a single-record {data, meta}
// response envelope — currently just ResourceTable, mirroring Options
// above.
type DataMeta struct {
	ResourceTable string `json:"resource_table,omitempty"`
}

// Data is the {data, meta} envelope every single-record Get<X> handler
// returns (design.md §21). Only for a single domain model instance; a
// computed/aggregate response (GetVitals, GetCapabilities) is returned bare
// instead, since it has no backing table row a client could restrict.
type Data[T any] struct {
	Data T        `json:"data"`
	Meta DataMeta `json:"meta"`
}

// NewData wraps a single fetched record in the {data, meta} envelope,
// auto-populating ResourceTable from v's TableName() (empty when v isn't a
// TableNamer).
func NewData[T any](v T) Data[T] {
	return Data[T]{Data: v, Meta: DataMeta{ResourceTable: resourceTableOf(v)}}
}
