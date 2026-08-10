package handlers

import (
	"errors"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/modules/patients/repo"
	personsrepo "github.com/tabibumrs/tabibu-server/modules/persons/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type updatePatientRequest struct {
	BloodGroup         *enums.BloodGroup `json:"blood_group"`
	AllergyStatus      *string           `json:"allergy_status"`
	GivenName          *string           `json:"given_name"`
	MiddleName         *string           `json:"middle_name"`
	FamilyName         *string           `json:"family_name"`
	Salutation         *string           `json:"salutation"`
	Sex                *enums.Sex        `json:"sex"`
	Birthdate          *string           `json:"birthdate"`
	BirthdateEstimated *bool             `json:"birthdate_estimated"`
	Phone              *string           `json:"primary_phone"`
	AltPhone           *string           `json:"alt_phone"`
	Email              *string           `json:"email"`
}

// UpdatePatient handles PUT /patients/:id. Same per-record ACL check as Get
// — an individually-restricted patient stays invisible to editing, not just
// reading.
func (h *Handler) UpdatePatient(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}

	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return h.Error(c, apierr.CodeUnauthenticated)
	}
	can, err := h.rbac.CanAccessResource(c.Context(), claims.UserID, claims.RoleID, claims.IsSuperAdmin, "patients", id)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	if !can {
		return h.Error(c, apierr.CodeForbidden)
	}

	req := new(updatePatientRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	updateReq := models.UpdatePatientRequest{
		BloodGroup:         req.BloodGroup,
		AllergyStatus:      req.AllergyStatus,
		GivenName:          req.GivenName,
		MiddleName:         req.MiddleName,
		FamilyName:         req.FamilyName,
		Salutation:         req.Salutation,
		Sex:                req.Sex,
		Birthdate:          req.Birthdate,
		BirthdateEstimated: req.BirthdateEstimated,
		Phone:              req.Phone,
		AltPhone:           req.AltPhone,
		Email:              req.Email,
	}

	patient, err := h.repo.UpdatePatient(c.Context(), id, updateReq)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrPatientNotFound):
			return h.Error(c, apierr.CodePatientNotFound)
		case errors.Is(err, personsrepo.ErrEmailTaken):
			return h.Error(c, apierr.CodeEmailTaken)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}

	if err := h.messaging.PublishPatientUpdated(c.Context(), patient); err != nil {
		logger.Error(err.Error())
	}

	return c.JSON(listquery.NewData(patient))
}
