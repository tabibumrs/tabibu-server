package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/modules/persons/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// CreateNextOfKin handles POST /persons/:id/next-of-kin — one call creates
// both the kin's own Person row and a Relationship linking them, per the
// journey doc treating "next of kin: name+phone" as one form section.
func (h *Handler) CreateNextOfKin(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if _, err := h.repo.GetPerson(c.Context(), id); err != nil {
		return h.Error(c, apierr.CodePersonNotFound)
	}

	req := new(models.NextOfKinRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.GivenName == "" || req.FamilyName == "" || req.PrimaryPhone == "" {
		return h.Error(c, apierr.CodeNextOfKinFieldsRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	result, err := h.repo.CreateNextOfKin(c.Context(), claims, id, *req)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(result)
}

type updateRelationshipRequest struct {
	IsEmergencyContact *bool `json:"is_emergency_contact"`
	RelationshipTypeID *int  `json:"relationship_type_id"`
}

// UpdateNextOfKin handles PUT /persons/:id/next-of-kin/:relationshipId —
// only the Relationship's own fields (IsEmergencyContact,
// RelationshipTypeID). The kin's own name/phone are edited via the generic
// PUT /persons/:id (using NextOfKinResult.person.id from the original
// create response), not this route — see models.UpdateRelationshipRequest's
// doc comment.
func (h *Handler) UpdateNextOfKin(c *pine.Ctx) error {
	relationshipID, err := strconv.ParseInt(c.Params("relationshipId"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(updateRelationshipRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	rel, err := h.repo.UpdateRelationship(c.Context(), relationshipID, models.UpdateRelationshipRequest{
		IsEmergencyContact: req.IsEmergencyContact,
		RelationshipTypeID: req.RelationshipTypeID,
	})
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrRelationshipNotFound):
			return h.Error(c, apierr.CodeRelationshipNotFound)
		case errors.Is(err, repo.ErrUnknownRelationshipType):
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), err.Error())
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.JSON(listquery.NewData(rel))
}

// ListRelationships handles GET /persons/:id/relationships?direction=as_subject|as_kin.
// Any value other than "as_kin" (including omitted) is treated as
// "as_subject" — the person's own next-of-kin.
func (h *Handler) ListRelationships(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if _, err := h.repo.GetPerson(c.Context(), id); err != nil {
		return h.Error(c, apierr.CodePersonNotFound)
	}
	p, err := listquery.ParseParams(c, []string{"id"}, "id", listquery.OrderAsc)
	if err != nil {
		return err
	}
	direction := c.Query("direction")
	page, err := h.repo.ListRelationships(c.Context(), id, direction, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}
