package handlers

import (
	"fmt"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/concepts/models"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// ListConcepts handles GET /concepts — browse/search the concept dictionary
// for management UIs. Generic over any concept, not tied to a specific set.
func (h *Handler) ListConcepts(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"name", "created_at"}, "name", listquery.OrderAsc)
	if err != nil {
		return err
	}
	filters := models.ListConceptsFilters{
		Query:          c.Query("query"),
		IncludeRetired: c.Query("include_retired") == "true",
	}
	if v := c.Query("class_id"); v != "" {
		if n, convErr := parseIntQuery(v); convErr == nil {
			filters.ClassID = n
		}
	}
	if v := c.Query("datatype_id"); v != "" {
		if n, convErr := parseIntQuery(v); convErr == nil {
			filters.DatatypeID = n
		}
	}
	page, err := h.repo.ListConcepts(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// ListConceptClasses handles GET /concepts/classes — reference data for
// populating a "filter by class" control in a concept-management UI.
func (h *Handler) ListConceptClasses(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"name"}, "name", listquery.OrderAsc)
	if err != nil {
		return err
	}
	filters := models.ListConceptClassesFilters{
		Query:          c.Query("query"),
		IncludeRetired: c.Query("include_retired") == "true",
	}
	page, err := h.repo.ListConceptClasses(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// ListConceptDatatypes handles GET /concepts/datatypes.
func (h *Handler) ListConceptDatatypes(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"name"}, "name", listquery.OrderAsc)
	if err != nil {
		return err
	}
	page, err := h.repo.ListConceptDatatypes(c.Context(), p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func parseIntQuery(s string) (int, error) {
	n := 0
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0, fmt.Errorf("not an integer")
		}
		n = n*10 + int(ch-'0')
	}
	return n, nil
}
