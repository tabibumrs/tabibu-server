package handlers

import (
	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
)

// ListEnums handles GET /enums — returns every PostgreSQL enum's valid values,
// keyed by enum name, so the frontend can fetch this once at startup and
// render <select> options for any enum-backed field without hardcoding
// valid values client-side.
func (h *Handler) ListEnums(c *pine.Ctx) error {
	return c.JSON(enums.Catalog())
}
