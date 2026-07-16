package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type createQueueEntryRequest struct {
	VisitID      int64  `json:"visit_id" pine:"required"`
	Service      string `json:"service"`
	DepartmentID *int64 `json:"department_id,omitempty"`
}

// CreateQueueEntry handles POST /patients/:id/queue — journey §1d "Service
// Pre-Registration ('Queue Check')". No priority field — triage-priority
// assignment (§2c) is out of scope here.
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

	entry, err := h.repo.CreateQueueEntry(c.Context(), id, req.VisitID, service, req.DepartmentID)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(entry)
}

func (h *Handler) ListQueueEntries(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	p, err := listquery.ParseParams(c, []string{"created_at"}, "created_at", listquery.OrderDesc)
	if err != nil {
		return err
	}
	page, err := h.repo.ListQueueEntriesForPatient(c.Context(), id, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}
