package handlers

import (
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	adminpriv "github.com/tabibumrs/tabibu-server/modules/admin/privileges"
	billingpriv "github.com/tabibumrs/tabibu-server/modules/billing/privileges"
	"github.com/tabibumrs/tabibu-server/modules/dashboard/models"
	"github.com/tabibumrs/tabibu-server/modules/dashboard/repo"
	inventorypriv "github.com/tabibumrs/tabibu-server/modules/inventory/privileges"
	orderspriv "github.com/tabibumrs/tabibu-server/modules/orders/privileges"
	patientspriv "github.com/tabibumrs/tabibu-server/modules/patients/privileges"
	visitspriv "github.com/tabibumrs/tabibu-server/modules/visits/privileges"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
)

type Handler struct {
	apierr.Responder
	repo repo.Repository
	rbac module.RBACChecker
}

func New(r repo.Repository, rbac module.RBACChecker) *Handler {
	return &Handler{repo: r, rbac: rbac}
}

// rangeFor is the last 7 (week) or 30 (month) days, today included.
func rangeFor(name string, now time.Time) models.Range {
	days := 7
	if name == "month" {
		days = 30
	} else {
		name = "week"
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	from := today.AddDate(0, 0, -(days - 1))
	_, offset := now.Zone()
	r := models.Range{Name: name, From: from, To: today.AddDate(0, 0, 1), OffsetSecs: offset}
	for i := 0; i < days; i++ {
		r.Days = append(r.Days, from.AddDate(0, 0, i))
	}
	return r
}

// GetDashboard handles GET /dashboard?range=week|month. Every section is
// gated by the privilege that would let the caller see the same data in
// its own module, so a cashier gets billing, a nurse the queue and visits,
// an administrator everything — from one endpoint.
func (h *Handler) GetDashboard(c *pine.Ctx) error {
	claims, ok := middlewares.CurrentUser(c)
	if !ok && h.rbac != nil {
		return h.Error(c, apierr.CodeUnauthenticated)
	}
	can := func(priv string) (bool, error) { return h.allowed(c, claims, priv) }

	now := time.Now()
	rg := rangeFor(c.Query("range"), now)
	ctx := c.Context()
	out := models.Dashboard{Range: rg}

	type section struct {
		priv string
		run  func() error
	}
	sections := []section{
		{patientspriv.ViewPatients, func() error {
			s, err := h.repo.PatientsSection(ctx, rg)
			out.Patients = &s
			return err
		}},
		{patientspriv.ViewPatients, func() error {
			s, err := h.repo.QueueSection(ctx, rg)
			out.Queue = &s
			return err
		}},
		{visitspriv.Read, func() error {
			s, err := h.repo.VisitsSection(ctx, rg)
			out.Visits = &s
			return err
		}},
		{visitspriv.Read, func() error {
			s, err := h.repo.AppointmentsSection(ctx, rg, now)
			out.Appointments = &s
			return err
		}},
		{orderspriv.Read, func() error {
			s, err := h.repo.OrdersSection(ctx, rg)
			out.Orders = &s
			return err
		}},
		{billingpriv.Read, func() error {
			s, err := h.repo.BillingSection(ctx, rg)
			out.Billing = &s
			return err
		}},
		{inventorypriv.Read, func() error {
			s, err := h.repo.InventorySection(ctx, rg, now)
			out.Inventory = &s
			return err
		}},
		{adminpriv.ViewUsers, func() error {
			s, err := h.repo.AdminSection(ctx, rg, now)
			out.Admin = &s
			return err
		}},
	}
	for _, s := range sections {
		ok, err := can(s.priv)
		if err != nil {
			return h.Error(c, apierr.CodeInternal, err)
		}
		if !ok {
			continue
		}
		if err := s.run(); err != nil {
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.JSON(map[string]any{"data": out})
}

func (h *Handler) allowed(c *pine.Ctx, claims auth.Claims, priv string) (bool, error) {
	// nil checker: the API-key routes, where the key is the boundary.
	if h.rbac == nil || claims.IsSuperAdmin {
		return true, nil
	}
	if claims.IsExtension() {
		for _, p := range claims.Privileges {
			if p == priv {
				return true, nil
			}
		}
		return false, nil
	}
	return h.rbac.HasPrivilege(c.Context(), claims.RoleID, priv)
}
