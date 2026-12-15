package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/modules/patients/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type createQueueEntryRequest struct {
	VisitID      int64                `json:"visit_id" pine:"required"`
	Service      string               `json:"service"`
	DepartmentID *int64               `json:"department_id,omitempty"`
	Priority     enums.TriagePriority `json:"priority,omitempty"`
}

type updateQueueEntryRequest struct {
	Service      *string               `json:"service"`
	DepartmentID *int64                `json:"department_id"`
	Priority     *enums.TriagePriority `json:"priority"`
}

// CreateQueueEntry handles POST /patients/:id/queue — journey §1d "Service
// Pre-Registration ('Queue Check')". Priority defaults to not_urgent when
// omitted, same as the column's own DB default — full triage-priority
// *re*-assignment later in the visit (§2c) is still out of scope here,
// this only lets reception set it at queue-check time.
func (h *Handler) CreateQueueEntry(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(createQueueEntryRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.VisitID == 0 {
		return h.Error(c, apierr.CodeVisitIDRequired)
	}
	service := req.Service
	if service == "" {
		service = "triage"
	}
	priority := req.Priority
	if priority == "" {
		priority = enums.TriagePriorityNotUrgent
	}

	entry, err := h.repo.CreateQueueEntry(c.Context(), id, req.VisitID, service, req.DepartmentID, priority)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(entry)
}

// UpdateQueueEntry handles PUT /patients/:id/queue/:queueId — journey §2c's
// deferred triage-priority re-assignment, plus department/service re-routing.
func (h *Handler) UpdateQueueEntry(c *pine.Ctx) error {
	queueID, err := strconv.ParseInt(c.Params("queueId"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(updateQueueEntryRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	entry, err := h.repo.UpdateQueueEntry(c.Context(), queueID, models.UpdateQueueEntryRequest{
		Service:      req.Service,
		DepartmentID: req.DepartmentID,
		Priority:     req.Priority,
	})
	if err != nil {
		if errors.Is(err, repo.ErrQueueEntryNotFound) {
			return h.Error(c, apierr.CodeQueueEntryNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(listquery.NewData(entry))
}

// ListQueueEntries handles GET /patients/queue — serves both "everyone
// currently queued" (no filters) and "one patient's own queue history"
// (?patient_id=), the same "one flat list route, patient_id as an optional
// filter" shape as clinical's ListVitals.
func (h *Handler) ListQueueEntries(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"created_at"}, "created_at", listquery.OrderDesc)
	if err != nil {
		return err
	}

	filters := models.ListQueueFilters{PatientID: c.Query("patient_id")}
	if v := c.Query("visit_id"); v != "" {
		if n, err := listquery.ParseUintQuery(v); err == nil {
			filters.VisitID = int64(n)
		}
	}
	if v := c.Query("department_id"); v != "" {
		if n, err := listquery.ParseUintQuery(v); err == nil {
			filters.DepartmentID = int64(n)
		}
	}
	if v := c.Query("priority"); v != "" {
		pr := enums.TriagePriority(v)
		switch pr {
		case enums.TriagePriorityEmergency, enums.TriagePriorityUrgent, enums.TriagePriorityNotUrgent:
			filters.Priority = pr
		default:
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), fmt.Sprintf("invalid priority %q", v))
		}
	}

	page, err := h.repo.ListQueueEntries(c.Context(), filters, p, listquery.ParseIncludes(c))
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}
