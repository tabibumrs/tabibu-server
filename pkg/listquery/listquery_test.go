package listquery

import (
	"testing"

	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

func TestParseParams(t *testing.T) {
	tests := []struct {
		name        string
		page        string
		perPage     string
		sort        string
		order       string
		validSorts  []string
		wantCode    apierr.Code
		wantPage    int
		wantPerPage int
		wantSort    string
		wantOrder   SortOrder
	}{
		{name: "defaults", validSorts: []string{"created_at"}, wantPage: DefaultPage, wantPerPage: DefaultPerPage, wantSort: "created_at", wantOrder: OrderDesc},
		{name: "per_page out of range clamps silently", perPage: "500", wantPerPage: MaxPerPage},
		{name: "page=0 invalid", page: "0", wantCode: apierr.CodeInvalidPageParam},
		{name: "page=-1 invalid", page: "-1", wantCode: apierr.CodeInvalidPageParam},
		{name: "page=abc invalid", page: "abc", wantCode: apierr.CodeInvalidPageParam},
		{name: "page=1.5 invalid", page: "1.5", wantCode: apierr.CodeInvalidPageParam},
		{name: "per_page=0 invalid", perPage: "0", wantCode: apierr.CodeInvalidPerPageParam},
		{name: "per_page=-5 invalid", perPage: "-5", wantCode: apierr.CodeInvalidPerPageParam},
		{name: "per_page=abc invalid", perPage: "abc", wantCode: apierr.CodeInvalidPerPageParam},
		{name: "unknown sort field invalid", sort: "nonsense", validSorts: []string{"created_at", "name"}, wantCode: apierr.CodeInvalidSortField},
		{name: "valid non-default sort field", sort: "name", validSorts: []string{"created_at", "name"}, wantSort: "name"},
		{name: "order=ascending invalid", order: "ascending", wantCode: apierr.CodeInvalidSortOrder},
		{name: "order=up invalid", order: "up", wantCode: apierr.CodeInvalidSortOrder},
		{name: "order=down invalid", order: "down", wantCode: apierr.CodeInvalidSortOrder},
		{name: "order with trailing space invalid", order: "ASC ", wantCode: apierr.CodeInvalidSortOrder},
		{name: "sort order is case-insensitive", order: "ASC", wantOrder: OrderAsc},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, code := parseParams(tt.page, tt.perPage, tt.sort, tt.order, tt.validSorts, "created_at", OrderDesc)
			if code != tt.wantCode {
				t.Fatalf("expected code %q, got %q", tt.wantCode, code)
			}
			if tt.wantPage != 0 && p.Page != tt.wantPage {
				t.Fatalf("expected page %d, got %d", tt.wantPage, p.Page)
			}
			if tt.wantPerPage != 0 && p.PerPage != tt.wantPerPage {
				t.Fatalf("expected per_page %d, got %d", tt.wantPerPage, p.PerPage)
			}
			if tt.wantSort != "" && p.Sort != tt.wantSort {
				t.Fatalf("expected sort %q, got %q", tt.wantSort, p.Sort)
			}
			if tt.wantOrder != "" && p.Order != tt.wantOrder {
				t.Fatalf("expected order %q, got %q", tt.wantOrder, p.Order)
			}
		})
	}
}

func TestParamsLimitOffset(t *testing.T) {
	p := Params{Page: 3, PerPage: 20}
	if got := p.Limit(); got != 20 {
		t.Fatalf("expected limit 20, got %d", got)
	}
	if got := p.Offset(); got != 40 {
		t.Fatalf("expected offset 40, got %d", got)
	}
}

func TestNewPageTotalPages(t *testing.T) {
	tests := []struct {
		name       string
		total      int64
		perPage    int
		wantTotalP int
	}{
		{"zero total", 0, 20, 1},
		{"exact multiple", 40, 20, 2},
		{"with remainder", 41, 20, 3},
		{"fewer than one page", 5, 20, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page := NewPage([]string{}, tt.total, Params{Page: 1, PerPage: tt.perPage}, nil, nil)
			if page.Options.Meta.TotalPages != tt.wantTotalP {
				t.Fatalf("expected total_pages %d, got %d", tt.wantTotalP, page.Options.Meta.TotalPages)
			}
			if page.Options.Meta.Total != tt.total {
				t.Fatalf("expected total %d, got %d", tt.total, page.Options.Meta.Total)
			}
		})
	}
}

func TestNewPageNilDataBecomesEmptySlice(t *testing.T) {
	var data []string
	page := NewPage(data, 0, Params{Page: 1, PerPage: 20}, nil, nil)
	if page.Data == nil {
		t.Fatal("expected Data to be an empty slice, not nil, so JSON encodes [] rather than null")
	}
	if len(page.Data) != 0 {
		t.Fatalf("expected empty Data, got %d items", len(page.Data))
	}
}
