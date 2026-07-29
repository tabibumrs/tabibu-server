package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/modules/persons/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type createAttributeRequest struct {
	AttributeType string `json:"attribute_type"`
	Value         string `json:"value"`
}

// CreateAttribute handles POST /persons/:id/attributes — a generic EAV
// route (e.g. {"attribute_type": "preferred_language", "value": "sw"}), not
// language-specific, so any future attribute type reuses it for free.
func (h *Handler) CreateAttribute(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if _, err := h.repo.GetPerson(c.Context(), id); err != nil {
		return h.Error(c, apierr.CodePersonNotFound)
	}

	req := new(createAttributeRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.AttributeType == "" || req.Value == "" {
		return h.Error(c, apierr.CodeAttributeTypeAndValueRequired)
	}

	attr, err := h.repo.CreatePersonAttribute(c.Context(), id, req.AttributeType, req.Value)
	if err != nil {
		if errors.Is(err, repo.ErrUnknownAttributeType) {
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), err.Error())
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(attr)
}

type updateAttributeRequest struct {
	Value *string `json:"value"`
}

// UpdateAttribute handles PUT /persons/:id/attributes/:attributeId.
func (h *Handler) UpdateAttribute(c *pine.Ctx) error {
	attributeID, err := strconv.ParseInt(c.Params("attributeId"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(updateAttributeRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	attr, err := h.repo.UpdateAttribute(c.Context(), attributeID, models.UpdateAttributeRequest{
		Value: req.Value,
	})
	if err != nil {
		if errors.Is(err, repo.ErrAttributeNotFound) {
			return h.Error(c, apierr.CodeAttributeNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(listquery.NewData(attr))
}

func (h *Handler) ListAttributes(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	p, err := listquery.ParseParams(c, []string{"id"}, "id", listquery.OrderAsc)
	if err != nil {
		return err
	}
	page, err := h.repo.ListPersonAttributes(c.Context(), id, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// VoidAttribute handles DELETE /persons/:id/attributes/:attributeId.
func (h *Handler) VoidAttribute(c *pine.Ctx) error {
	attributeID, err := strconv.ParseInt(c.Params("attributeId"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if err := h.repo.VoidPersonAttribute(c.Context(), attributeID); err != nil {
		if errors.Is(err, repo.ErrAttributeNotFound) {
			return h.Error(c, apierr.CodeAttributeNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

// ListAttributeTypes handles GET /persons/attribute-types — the catalog of
// capturable person attributes (e.g. preferred_language, occupation). A
// frontend should fetch this before rendering a registration/patient-journey
// form so it can build attribute-capture fields dynamically, ordered by
// sort_weight, instead of hardcoding a fixed field list — each hospital can
// declare its own set via CreateAttributeType below.
func (h *Handler) ListAttributeTypes(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"sort_weight", "name"}, "sort_weight", listquery.OrderAsc)
	if err != nil {
		return err
	}
	filters := models.ListAttributeTypesFilters{
		Query:          c.Query("query"),
		IncludeRetired: c.Query("include_retired") == "true",
	}
	page, err := h.repo.ListAttributeTypes(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

type createAttributeTypeRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Datatype    string `json:"datatype"`
	SortWeight  int    `json:"sort_weight"`
}

// CreateAttributeType handles POST /persons/attribute-types — lets a
// hospital declare a new capturable person attribute (e.g. "occupation")
// with zero other backend changes; CreateAttribute already resolves any
// name in this catalog dynamically.
func (h *Handler) CreateAttributeType(c *pine.Ctx) error {
	req := new(createAttributeTypeRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.Name == "" {
		return h.Error(c, apierr.CodeNameRequired)
	}

	datatype := enums.AttrDatatypeText
	if req.Datatype != "" {
		dt := enums.AttrDatatype(req.Datatype)
		switch dt {
		case enums.AttrDatatypeText, enums.AttrDatatypeNumeric, enums.AttrDatatypeBoolean, enums.AttrDatatypeDate, enums.AttrDatatypeDatetime, enums.AttrDatatypeCoded:
			datatype = dt
		default:
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), fmt.Sprintf("invalid datatype %q", req.Datatype))
		}
	}

	attrType, err := h.repo.CreateAttributeType(c.Context(), models.CreateAttributeTypeRequest{
		Name:        req.Name,
		Description: req.Description,
		Datatype:    datatype,
		SortWeight:  req.SortWeight,
	})
	if err != nil {
		if errors.Is(err, repo.ErrAttributeTypeNameTaken) {
			return h.Error(c, apierr.CodeAttributeTypeNameTaken)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(attrType)
}

func (h *Handler) GetAttributeType(c *pine.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	attrType, err := h.repo.GetAttributeType(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeAttributeTypeNotFound)
	}
	return c.JSON(listquery.NewData(attrType))
}

type updateAttributeTypeRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Datatype    *string `json:"datatype"`
	SortWeight  *int    `json:"sort_weight"`
}

func (h *Handler) UpdateAttributeType(c *pine.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	req := new(updateAttributeTypeRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	var datatype *enums.AttrDatatype
	if req.Datatype != nil {
		dt := enums.AttrDatatype(*req.Datatype)
		switch dt {
		case enums.AttrDatatypeText, enums.AttrDatatypeNumeric, enums.AttrDatatypeBoolean, enums.AttrDatatypeDate, enums.AttrDatatypeDatetime, enums.AttrDatatypeCoded:
			datatype = &dt
		default:
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), fmt.Sprintf("invalid datatype %q", *req.Datatype))
		}
	}

	attrType, err := h.repo.UpdateAttributeType(c.Context(), id, models.UpdateAttributeTypeRequest{
		Name:        req.Name,
		Description: req.Description,
		Datatype:    datatype,
		SortWeight:  req.SortWeight,
	})
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrAttributeTypeNotFound):
			return h.Error(c, apierr.CodeAttributeTypeNotFound)
		case errors.Is(err, repo.ErrAttributeTypeNameTaken):
			return h.Error(c, apierr.CodeAttributeTypeNameTaken)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.JSON(listquery.NewData(attrType))
}

// RetireAttributeType handles DELETE /persons/attribute-types/:id.
func (h *Handler) RetireAttributeType(c *pine.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if err := h.repo.RetireAttributeType(c.Context(), id); err != nil {
		if errors.Is(err, repo.ErrAttributeTypeNotFound) {
			return h.Error(c, apierr.CodeAttributeTypeNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}
