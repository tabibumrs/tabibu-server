package billing

import (
	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/billing/handlers"
	"github.com/tabibumrs/tabibu-server/modules/billing/messaging"
	"github.com/tabibumrs/tabibu-server/modules/billing/privileges"
	"github.com/tabibumrs/tabibu-server/modules/billing/repo"
	"github.com/tabibumrs/tabibu-server/modules/orders"
	"github.com/tabibumrs/tabibu-server/modules/visits"

	_ "github.com/tabibumrs/tabibu-server/modules/billing/privileges"
)

type Service = repo.Repository

type Deps struct {
	Orders orders.Service
	Visits visits.Service
}

type Module struct {
	repo.Repository
	auth      module.AuthDeps
	messaging *messaging.Manager
}

var _ Service = (*Module)(nil)

func New(deps module.Deps, d Deps) *Module {
	return &Module{
		Repository: repo.New(deps.DB, d.Orders, d.Visits),
		auth:       deps.Auth,
		// Cash-only billing makes no InvokeAction calls and publishes to
		// the broker directly via this Manager — extRuntime isn't threaded
		// in here; a future PR adding real provider dispatch is where that
		// happens (see design notes: settleTransaction is the seam).
		messaging: messaging.New(deps.Broker),
	}
}

func (m *Module) Name() string { return "billing" }

func (m *Module) Service() Service { return m.Repository }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.messaging)

	write := v1.Group("/billing", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	write.Post("/bills", h.GenerateBill)
	write.Post("/bills/:id/payments", h.RecordPayment)

	read := v1.Group("/billing", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	read.Get("/bills", h.ListBills)
	read.Get("/bills/summary", h.GetBillingSummary)
	read.Get("/bills/:id", h.GetBill)
	read.Get("/providers", h.ListProviders)
}

// RegisterAPIRoutes implements module.APIModule — billing under
// /v1/api/billing for the CLI (API-key auth; the key is the boundary).
func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository, m.messaging)
	g := v1api.Group("/billing")
	g.Post("/bills", h.GenerateBill)
	g.Post("/bills/:id/payments", h.RecordPayment)
	g.Get("/bills", h.ListBills)
	g.Get("/bills/summary", h.GetBillingSummary)
	g.Get("/bills/:id", h.GetBill)
	g.Get("/providers", h.ListProviders)
}
