package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/modules/visits/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

func (h *Handler) appointmentError(c *pine.Ctx, err error) error {
	switch {
	case errors.Is(err, repo.ErrAppointmentNotFound):
		return h.Error(c, apierr.CodeAppointmentNotFound)
	case errors.Is(err, repo.ErrAppointmentClosed):
		return h.Error(c, apierr.CodeAppointmentClosed)
	case errors.Is(err, repo.ErrPatientNotFound):
		return h.Error(c, apierr.CodePatientNotFound)
	case errors.Is(err, repo.ErrVisitTypeNotFound):
		return h.Error(c, apierr.CodeVisitTypeNotFound)
	default:
		return h.Error(c, apierr.CodeInternal, err)
	}
}

func parseTimeQuery(v string) (*time.Time, error) {
	if v == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, v); err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("invalid time %q", v)
}

// ListAppointments handles GET /appointments — a calendar asks for its
// visible range with ?from=&to=; ?include=patient brings names along.
func (h *Handler) ListAppointments(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"scheduled_at", "created_at"}, "scheduled_at", listquery.OrderAsc)
	if err != nil {
		return err
	}
	f := models.ListAppointmentsFilters{
		PatientID: c.Query("patient_id"),
		StaffID:   c.Query("staff_id"),
	}
	if v := c.Query("department_id"); v != "" {
		if n, err := listquery.ParseUintQuery(v); err == nil {
			f.DepartmentID = int64(n)
		}
	}
	if v := c.Query("status"); v != "" {
		s := enums.AppointmentStatus(v)
		switch s {
		case enums.AppointmentStatusScheduled, enums.AppointmentStatusRescheduled, enums.AppointmentStatusOngoing,
			enums.AppointmentStatusCompleted, enums.AppointmentStatusCancelled:
			f.Status = s
		default:
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), fmt.Sprintf("invalid status %q", v))
		}
	}
	if f.From, err = parseTimeQuery(c.Query("from")); err != nil {
		return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), err.Error())
	}
	if f.To, err = parseTimeQuery(c.Query("to")); err != nil {
		return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), err.Error())
	}
	page, err := h.repo.ListAppointments(c.Context(), f, p, listquery.ParseIncludes(c))
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func (h *Handler) GetAppointment(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	a, err := h.repo.GetAppointment(c.Context(), id)
	if err != nil {
		return h.appointmentError(c, err)
	}
	return c.JSON(listquery.NewData(a))
}

func (h *Handler) CreateAppointment(c *pine.Ctx) error {
	req := new(models.CreateAppointmentRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.PatientID == "" || req.DepartmentID == 0 || req.ScheduledAt.IsZero() {
		return h.Error(c, apierr.CodeAppointmentFieldsRequired)
	}
	claims, _ := middlewares.CurrentUser(c)
	a, err := h.repo.CreateAppointment(c.Context(), claims, *req)
	if err != nil {
		return h.appointmentError(c, err)
	}
	return c.Status(http.StatusCreated).JSON(listquery.NewData(a))
}

func (h *Handler) UpdateAppointment(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	req := new(models.UpdateAppointmentRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.Status != nil {
		switch *req.Status {
		case enums.AppointmentStatusCancelled, enums.AppointmentStatusCompleted:
		default:
			return h.Error(c, apierr.CodeInvalidAppointmentStatus)
		}
	}
	a, err := h.repo.UpdateAppointment(c.Context(), id, *req)
	if err != nil {
		return h.appointmentError(c, err)
	}
	return c.JSON(listquery.NewData(a))
}

func (h *Handler) VoidAppointment(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if err := h.repo.VoidAppointment(c.Context(), id); err != nil {
		return h.appointmentError(c, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

// CheckInAppointment handles POST /appointments/:id/check-in — the patient
// has arrived: the appointment goes ongoing and a visit opens.
func (h *Handler) CheckInAppointment(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	claims, _ := middlewares.CurrentUser(c)
	a, visit, err := h.repo.CheckInAppointment(c.Context(), claims, id)
	if err != nil {
		return h.appointmentError(c, err)
	}
	return c.JSON(listquery.NewData(map[string]any{"appointment": a, "visit": visit}))
}
