package listquery

import (
	"testing"

	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

func TestParseParamsDefaults(t *testing.T) {
	p, code := parseParams("", "", "", "", []string{"created_at"}, "created_at", OrderDesc)
	if code != "" {
		t.Fatalf("expected no error, got code %q", code)
	}
	if p.Page != DefaultPage {
		t.Fatalf("expected page %d, got %d", DefaultPage, p.Page)
	}
	if p.PerPage != DefaultPerPage {
		t.Fatalf("expected per_page %d, got %d", DefaultPerPage, p.PerPage)
	}
	if p.Sort != "created_at" {
		t.Fatalf("expected sort %q, got %q", "created_at", p.Sort)
	}
	if p.Order != OrderDesc {
		t.Fatalf("expected order %q, got %q", OrderDesc, p.Order)
	}
}

func TestParseParamsPerPageClampsSilently(t *testing.T) {
	p, code := parseParams("", "500", "", "", nil, "created_at", OrderDesc)
	if code != "" {
		t.Fatalf("expected no error for an out-of-range per_page, got code %q", code)
	}
	if p.PerPage != MaxPerPage {
		t.Fatalf("expected per_page clamped to %d, got %d", MaxPerPage, p.PerPage)
	}
}

func TestParseParamsInvalidPage(t *testing.T) {
	tests := []string{"0", "-1", "abc", "1.5"}
	for _, raw := range tests {
		_, code := parseParams(raw, "", "", "", nil, "created_at", OrderDesc)
		if code != apierr.CodeInvalidPageParam {
			t.Errorf("page=%q: expected %s, got %q", raw, apierr.CodeInvalidPageParam, code)
		}
	}
}

func TestParseParamsInvalidPerPage(t *testing.T) {
	tests := []string{"0", "-5", "abc"}
	for _, raw := range tests {
		_, code := parseParams("", raw, "", "", nil, "created_at", OrderDesc)
		if code != apierr.CodeInvalidPerPageParam {
			t.Errorf("per_page=%q: expected %s, got %q", raw, apierr.CodeInvalidPerPageParam, code)
		}
	}
}

func TestParseParamsInvalidSortField(t *testing.T) {
	_, code := parseParams("", "", "nonsense", "", []string{"created_at", "name"}, "created_at", OrderDesc)
	if code != apierr.CodeInvalidSortField {
		t.Fatalf("expected %s, got %q", apierr.CodeInvalidSortField, code)
	}
}

func TestParseParamsValidSortField(t *testing.T) {
	p, code := parseParams("", "", "name", "", []string{"created_at", "name"}, "created_at", OrderDesc)
	if code != "" {
		t.Fatalf("expected no error, got code %q", code)
	}
	if p.Sort != "name" {
		t.Fatalf("expected sort %q, got %q", "name", p.Sort)
	}
}

func TestParseParamsInvalidSortOrder(t *testing.T) {
	tests := []string{"ascending", "up", "down", "ASC "}
	for _, raw := range tests {
		_, code := parseParams("", "", "", raw, nil, "created_at", OrderDesc)
		if code != apierr.CodeInvalidSortOrder {
			t.Errorf("order=%q: expected %s, got %q", raw, apierr.CodeInvalidSortOrder, code)
		}
	}
}

func TestParseParamsSortOrderCaseInsensitive(t *testing.T) {
	p, code := parseParams("", "", "", "ASC", nil, "created_at", OrderDesc)
	if code != "" {
		t.Fatalf("expected no error, got code %q", code)
	}
	if p.Order != OrderAsc {
		t.Fatalf("expected order %q, got %q", OrderAsc, p.Order)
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
