package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/modules/persons/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type createPersonRequest struct {
	Sex          enums.Sex `json:"sex"           pine:"required"`
	Salutation   string    `json:"salutation"`
	GivenName    string    `json:"given_name"    pine:"required"`
	MiddleName   string    `json:"middle_name"`
	FamilyName   string    `json:"family_name"   pine:"required"`
	Birthdate    string    `json:"birthdate"`
	PrimaryPhone string    `json:"primary_phone"`
	AltPhone     string    `json:"alt_phone"`
	Email        string    `json:"email"`
}

func (h *Handler) Create(c *pine.Ctx) error {
	req := new(createPersonRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	p := models.Person{
		Sex:        req.Sex,
		Salutation: req.Salutation,
		GivenName:  req.GivenName,
		MiddleName: req.MiddleName,
		FamilyName: req.FamilyName,
	}
	if req.Email != "" {
		p.Email = &req.Email
	}
	if req.PrimaryPhone != "" {
		p.PrimaryPhone = &req.PrimaryPhone
	}
	if req.AltPhone != "" {
		p.AltPhone = &req.AltPhone
	}
	if req.Birthdate != "" {
		t, err := time.Parse("2006-01-02", req.Birthdate)
		if err != nil {
			return h.Error(c, apierr.CodeInvalidBirthdateFormat)
		}
		p.Birthdate = &t
	}

	claims, _ := middlewares.CurrentUser(c)
	created, err := h.repo.CreatePerson(c.Context(), claims, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(created)
}

func (h *Handler) Get(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	person, err := h.repo.GetPerson(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodePersonNotFound)
	}
	return c.JSON(listquery.NewData(person))
}

type updatePersonRequest struct {
	GivenName    *string    `json:"given_name"`
	FamilyName   *string    `json:"family_name"`
	Salutation   *string    `json:"salutation"`
	Sex          *enums.Sex `json:"sex"`
	Email        *string    `json:"email"`
	PrimaryPhone *string    `json:"primary_phone"`
}

// Update handles PUT /persons/:id. Only the fields the caller passes are
// changed — repo.UpdatePerson leaves the rest as-is.
func (h *Handler) Update(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	req := new(updatePersonRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	person, err := h.repo.UpdatePerson(c.Context(), id, repo.UpdatePersonRequest{
		GivenName:    req.GivenName,
		FamilyName:   req.FamilyName,
		Salutation:   req.Salutation,
		Sex:          req.Sex,
		Email:        req.Email,
		PrimaryPhone: req.PrimaryPhone,
	})
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrPersonNotFound):
			return h.Error(c, apierr.CodePersonNotFound)
		case errors.Is(err, repo.ErrEmailTaken):
			return h.Error(c, apierr.CodeEmailTaken)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}

	if err := h.messaging.PublishPersonUpdated(c.Context(), person); err != nil {
		logger.Error(err.Error())
	}

	return c.JSON(listquery.NewData(person))
}

func (h *Handler) List(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"created_at"}, "created_at", listquery.OrderDesc)
	if err != nil {
		return err
	}
	filters := models.ListFilters{Query: c.Query("query")}
	page, err := h.repo.ListPersons(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// VoidPerson handles DELETE /persons/:id.
func (h *Handler) VoidPerson(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return h.Error(c, apierr.CodeUnauthenticated)
	}
	reason := c.Query("reason")

	if err := h.repo.VoidPerson(c.Context(), id, claims.UserID, reason); err != nil {
		if errors.Is(err, repo.ErrPersonNotFound) {
			return h.Error(c, apierr.CodePersonNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}
