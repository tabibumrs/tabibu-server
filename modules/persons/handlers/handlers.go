package handlers

import (
	"net/http"
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/middlewares"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/persons/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/persons/repo"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/enums"
)

type Handler struct {
	repo repo.Repository
}

func New(r repo.Repository) *Handler {
	return &Handler{repo: r}
}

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
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid request body"})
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
			return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid birthdate format, expected YYYY-MM-DD"})
		}
		p.Birthdate = &t
	}

	claims, _ := middlewares.CurrentUser(c)
	created, err := h.repo.CreatePerson(c.Context(), claims, p)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(created)
}

func (h *Handler) Get(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "id is required"})
	}
	person, err := h.repo.GetPerson(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(map[string]string{"error": "person not found"})
	}
	return c.JSON(person)
}

func (h *Handler) List(c *pine.Ctx) error {
	query := c.Query("query")
	persons, err := h.repo.ListPersons(c.Context(), query)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.JSON(persons)
}
