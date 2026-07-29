package handlers

import (
	"errors"
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	personsrepo "github.com/tabibumrs/tabibu-server/modules/persons/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

func (h *Handler) RegisterPatient(c *pine.Ctx) error {
	req := new(models.RegisterRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.GivenName == "" || req.FamilyName == "" || req.Sex == "" {
		return h.Error(c, apierr.CodePersonFieldsRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	patient, err := h.repo.Register(c.Context(), claims, *req)
	if err != nil {
		if errors.Is(err, personsrepo.ErrEmailTaken) {
			return h.Error(c, apierr.CodeEmailTaken)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}

	if err := h.messaging.PublishPatientRegistered(c.Context(), patient); err != nil {
		logger.Error(err.Error())
	}

	return c.Status(http.StatusCreated).JSON(patient)
}
