package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/modules/persons/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// ListRelationshipTypes handles GET /persons/relationship-types — a client
// app fetches this on startup to render the "relationship to patient"
// <select> when capturing next of kin.
func (h *Handler) ListRelationshipTypes(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"a_is_to_b"}, "a_is_to_b", listquery.OrderAsc)
	if err != nil {
		return err
	}
	filters := models.ListRelationshipTypesFilters{
		Query:          c.Query("query"),
		IncludeRetired: c.Query("include_retired") == "true",
	}
	page, err := h.repo.ListRelationshipTypes(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func (h *Handler) GetRelationshipType(c *pine.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	rt, err := h.repo.GetRelationshipType(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeRelationshipTypeNotFound)
	}
	return c.JSON(listquery.NewData(rt))
}

type createRelationshipTypeRequest struct {
	AIsToB      string `json:"a_is_to_b"`
	BIsToA      string `json:"b_is_to_a"`
	Description string `json:"description"`
}

func (h *Handler) CreateRelationshipType(c *pine.Ctx) error {
	req := new(createRelationshipTypeRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.AIsToB == "" || req.BIsToA == "" {
		return h.Error(c, apierr.CodeRelationshipTypeFieldsRequired)
	}

	rt, err := h.repo.CreateRelationshipType(c.Context(), models.CreateRelationshipTypeRequest{
		AIsToB:      req.AIsToB,
		BIsToA:      req.BIsToA,
		Description: req.Description,
	})
	if err != nil {
		if errors.Is(err, repo.ErrRelationshipTypeNameTaken) {
			return h.Error(c, apierr.CodeRelationshipTypeNameTaken)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(rt)
}

type updateRelationshipTypeRequest struct {
	AIsToB      *string `json:"a_is_to_b"`
	BIsToA      *string `json:"b_is_to_a"`
	Description *string `json:"description"`
}

func (h *Handler) UpdateRelationshipType(c *pine.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	req := new(updateRelationshipTypeRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	rt, err := h.repo.UpdateRelationshipType(c.Context(), id, models.UpdateRelationshipTypeRequest{
		AIsToB:      req.AIsToB,
		BIsToA:      req.BIsToA,
		Description: req.Description,
	})
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrRelationshipTypeNotFound):
			return h.Error(c, apierr.CodeRelationshipTypeNotFound)
		case errors.Is(err, repo.ErrRelationshipTypeNameTaken):
			return h.Error(c, apierr.CodeRelationshipTypeNameTaken)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.JSON(rt)
}

// RetireRelationshipType handles DELETE /persons/relationship-types/:id.
func (h *Handler) RetireRelationshipType(c *pine.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if err := h.repo.RetireRelationshipType(c.Context(), id); err != nil {
		if errors.Is(err, repo.ErrRelationshipTypeNotFound) {
			return h.Error(c, apierr.CodeRelationshipTypeNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}
