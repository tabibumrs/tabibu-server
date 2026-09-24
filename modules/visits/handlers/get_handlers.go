package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

func (h *Handler) GetVisit(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	visit, err := h.repo.GetVisit(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeVisitNotFound)
	}
	return c.JSON(listquery.NewData(visit))
}

// ListVisits serves "all visits" (no filters), "one patient's visits"
// (?patient_id=), and "visits matching a search" (?patient_query=/
// ?patient_identifier=/?visit_type=, plus the visit-level filters below) —
// every query param is optional and they combine freely.
func (h *Handler) ListVisits(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"date_started"}, "date_started", listquery.OrderDesc)
	if err != nil {
		return err
	}

	filters := models.ListVisitsFilters{
		Query:                 c.Query("query"),
		PatientID:             c.Query("patient_id"),
		PatientIdentifier:     c.Query("patient_identifier"),
		PatientIdentifierType: c.Query("patient_identifier_type"),
		VisitTypeName:         c.Query("visit_type"),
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
	if v := c.Query("status"); v != "" {
		s := enums.VisitStatus(v)
		switch s {
		case enums.VisitStatusActive, enums.VisitStatusClosed, enums.VisitStatusCancelled:
			filters.Status = s
		default:
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), fmt.Sprintf("invalid status %q", v))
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
	page, err := h.repo.ListVisits(c.Context(), filters, p, includes)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// ListEncounters serves "all encounters" and "one patient's encounters"
// (?patient_id=) — patient_id filters encounters.patient_id directly (see
// ListEncountersFilters' own doc comment for why no join is needed).
func (h *Handler) ListEncounters(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"encounter_datetime"}, "encounter_datetime", listquery.OrderDesc)
	if err != nil {
		return err
	}

	filters := models.ListEncountersFilters{
		PatientID: c.Query("patient_id"),
	}
	if v := c.Query("visit_id"); v != "" {
		if n, err := listquery.ParseUintQuery(v); err == nil {
			filters.VisitID = int64(n)
		}
	}
	if v := c.Query("encounter_type_id"); v != "" {
		if n, err := listquery.ParseUintQuery(v); err == nil {
			filters.EncounterTypeID = int(n)
		}
	}
	if v := c.Query("department_id"); v != "" {
		if n, err := listquery.ParseUintQuery(v); err == nil {
			filters.DepartmentID = int64(n)
		}
	}
	if v := c.Query("status"); v != "" {
		s := enums.EncounterStatus(v)
		switch s {
		case enums.EncounterStatusOpen, enums.EncounterStatusOngoing, enums.EncounterStatusClosed, enums.EncounterStatusCancelled:
			filters.Status = s
		default:
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), fmt.Sprintf("invalid status %q", v))
		}
	}

	page, err := h.repo.ListEncounters(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func (h *Handler) ListVisitTypes(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"name"}, "name", listquery.OrderAsc)
	if err != nil {
		return err
	}
	filters := models.ListVisitTypesFilters{
		Query:          c.Query("query"),
		IncludeRetired: c.Query("include_retired") == "true",
	}
	page, err := h.repo.ListVisitTypes(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// ListEncounterTypes handles GET /encounters/types — a UI fetches this on
// startup (alongside GET /visits/types) to render the encounter-type
// <select> when starting an encounter.
func (h *Handler) ListEncounterTypes(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"name"}, "name", listquery.OrderAsc)
	if err != nil {
		return err
	}
	filters := models.ListEncounterTypesFilters{
		Query:          c.Query("query"),
		IncludeRetired: c.Query("include_retired") == "true",
	}
	page, err := h.repo.ListEncounterTypes(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func (h *Handler) GetEncounterType(c *pine.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	encType, err := h.repo.GetEncounterType(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeEncounterTypeNotFound)
	}
	return c.JSON(listquery.NewData(encType))
}

func (h *Handler) GetEncounter(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	enc, err := h.repo.GetEncounter(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeEncounterNotFound)
	}
	return c.JSON(listquery.NewData(enc))
}
