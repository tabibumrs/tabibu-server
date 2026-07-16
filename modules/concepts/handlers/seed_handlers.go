package handlers

import (
	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/concepts/models"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

// seedResponse is returned by every /concepts/seed/<table> route. Skipped
// rows (an unresolvable uuid/name reference) are reported here, not as an
// error — see repo.UpsertResult's doc comment for why.
type seedResponse struct {
	Upserted int      `json:"upserted"`
	Skipped  []string `json:"skipped,omitempty"`
}

func (h *Handler) SeedConceptClasses(c *pine.Ctx) error {
	req := new(struct {
		Rows []models.BundleConceptClass `json:"rows"`
	})
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	result, err := h.repo.UpsertConceptClasses(c.Context(), req.Rows)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(seedResponse{Upserted: result.Upserted, Skipped: result.Skipped})
}

func (h *Handler) SeedConceptDatatypes(c *pine.Ctx) error {
	req := new(struct {
		Rows []models.BundleConceptDatatype `json:"rows"`
	})
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	result, err := h.repo.UpsertConceptDatatypes(c.Context(), req.Rows)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(seedResponse{Upserted: result.Upserted, Skipped: result.Skipped})
}

func (h *Handler) SeedConcepts(c *pine.Ctx) error {
	req := new(struct {
		Rows []models.BundleConcept `json:"rows"`
	})
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	// claims.UserID is empty for API-key-authenticated requests (no human
	// user behind an API key) — repo.UpsertConcepts treats that as "leave
	// created_by/updated_by null" rather than writing an empty string.
	claims, _ := middlewares.CurrentUser(c)
	result, err := h.repo.UpsertConcepts(c.Context(), claims, req.Rows)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(seedResponse{Upserted: result.Upserted, Skipped: result.Skipped})
}

func (h *Handler) SeedConceptReferenceSources(c *pine.Ctx) error {
	req := new(struct {
		Rows []models.BundleConceptReferenceSource `json:"rows"`
	})
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	result, err := h.repo.UpsertConceptReferenceSources(c.Context(), req.Rows)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(seedResponse{Upserted: result.Upserted, Skipped: result.Skipped})
}

func (h *Handler) SeedConceptReferenceTerms(c *pine.Ctx) error {
	req := new(struct {
		Rows []models.BundleConceptReferenceTerm `json:"rows"`
	})
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	result, err := h.repo.UpsertConceptReferenceTerms(c.Context(), req.Rows)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(seedResponse{Upserted: result.Upserted, Skipped: result.Skipped})
}

func (h *Handler) SeedConceptNames(c *pine.Ctx) error {
	req := new(struct {
		Rows []models.BundleConceptName `json:"rows"`
	})
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	result, err := h.repo.UpsertConceptNames(c.Context(), req.Rows)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(seedResponse{Upserted: result.Upserted, Skipped: result.Skipped})
}

func (h *Handler) SeedConceptDescriptions(c *pine.Ctx) error {
	req := new(struct {
		Rows []models.BundleConceptDescription `json:"rows"`
	})
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	result, err := h.repo.UpsertConceptDescriptions(c.Context(), req.Rows)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(seedResponse{Upserted: result.Upserted, Skipped: result.Skipped})
}

func (h *Handler) SeedConceptNumerics(c *pine.Ctx) error {
	req := new(struct {
		Rows []models.BundleConceptNumeric `json:"rows"`
	})
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	result, err := h.repo.UpsertConceptNumerics(c.Context(), req.Rows)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(seedResponse{Upserted: result.Upserted, Skipped: result.Skipped})
}

func (h *Handler) SeedConceptAnswers(c *pine.Ctx) error {
	req := new(struct {
		Rows []models.BundleConceptAnswer `json:"rows"`
	})
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	result, err := h.repo.UpsertConceptAnswers(c.Context(), req.Rows)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(seedResponse{Upserted: result.Upserted, Skipped: result.Skipped})
}

func (h *Handler) SeedConceptSets(c *pine.Ctx) error {
	req := new(struct {
		Rows []models.BundleConceptSet `json:"rows"`
	})
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	result, err := h.repo.UpsertConceptSets(c.Context(), req.Rows)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(seedResponse{Upserted: result.Upserted, Skipped: result.Skipped})
}

func (h *Handler) SeedConceptReferenceMaps(c *pine.Ctx) error {
	req := new(struct {
		Rows []models.BundleConceptReferenceMap `json:"rows"`
	})
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	result, err := h.repo.UpsertConceptReferenceMaps(c.Context(), req.Rows)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(seedResponse{Upserted: result.Upserted, Skipped: result.Skipped})
}
