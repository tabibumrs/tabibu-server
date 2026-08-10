package handlers

import (
	"fmt"
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// ListPatients serves "all patients" (no filters) and "patients matching a
// search" — name/phone/identifier as before, plus the same visit-level
// filters GET /visits accepts (visit_type_id/department_id/visit_status/
// care_setting), so this one endpoint also answers "all in-patients", "all
// outpatients in department X", etc. — a frontend that already fetched
// GET /visits/types and GET /enums on startup reuses those same ids/enum
// values here. Every query param is optional and they combine freely.
func (h *Handler) ListPatients(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"created_at"}, "created_at", listquery.OrderDesc)
	if err != nil {
		return err
	}
	filters := models.ListFilters{
		Query:          c.Query("query"),
		Identifier:     c.Query("identifier"),
		IdentifierType: c.Query("identifier_type"),
		IncludeVoided:  c.Query("include_voided") == "true",
	}
	if v := c.Query("visit_type_id"); v != "" {
		if n, err := listquery.ParseUintQuery(v); err == nil {
			filters.VisitTypeID = n
		}
	}
	if v := c.Query("department_id"); v != "" {
		if n, err := listquery.ParseUintQuery(v); err == nil {
			filters.DepartmentID = int64(n)
		}
	}
	if v := c.Query("visit_status"); v != "" {
		s := enums.VisitStatus(v)
		switch s {
		case enums.VisitStatusActive, enums.VisitStatusClosed, enums.VisitStatusCancelled:
			filters.VisitStatus = s
		default:
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), fmt.Sprintf("invalid visit_status %q", v))
		}
	}
	if v := c.Query("care_setting"); v != "" {
		cs := enums.CareSetting(v)
		switch cs {
		case enums.CareSettingOutpatient, enums.CareSettingInpatient:
			filters.CareSetting = cs
		default:
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), fmt.Sprintf("invalid care_setting %q", v))
		}
	}

	includes := listquery.ParseIncludes(c)
	page, err := h.repo.ListPatients(c.Context(), filters, p, includes)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}
