package concepts

import (
	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/config"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/concepts/handlers"
	conceptprivileges "github.com/tabibumrs/tabibu-server/modules/concepts/privileges"
	"github.com/tabibumrs/tabibu-server/modules/concepts/repo"

	_ "github.com/tabibumrs/tabibu-server/modules/concepts/privileges"
)

type Service = repo.Repository

type Module struct {
	repo.Repository
	auth           module.AuthDeps
	cfg            config.ConceptsConfig
	configFilePath string // path to the running server's own tabibu.toml
}

var _ Service = (*Module)(nil)

// New constructs the concepts module. cfg.APIKey is never read for its
// value here — the gateway itself is only ever called by the CLI (tabibu
// concepts seed), never by this module; this module only receives
// already-fetched rows over its own HTTP API and writes them to Postgres.
// Its presence is checked (not its content) to report api_key_set in the
// gateway-config endpoints. configFilePath is borrowed from the top-level
// config.Config (not part of the [concepts] section) — needed by
// UpdateGatewayConfig's self-rewrite feature.
func New(deps module.Deps, cfg config.ConceptsConfig, configFilePath string) *Module {
	return &Module{
		Repository:     repo.New(deps.DB),
		auth:           deps.Auth,
		cfg:            cfg,
		configFilePath: configFilePath,
	}
}

func (m *Module) Name() string { return "concepts" }

// Service returns the cross-module read interface. Other modules depend on
// this, never on *Module directly.
func (m *Module) Service() Service { return m.Repository }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.cfg.BaseURL, m.cfg.HospitalID, m.cfg.APIKey != "", m.configFilePath)

	view := v1.Group("/concepts", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, conceptprivileges.ViewConceptGateway))
	view.Get("/gateway/config", h.GetGatewayConfig)

	manage := v1.Group("/concepts", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, conceptprivileges.ManageConceptGateway))
	manage.Put("/gateway/config", h.UpdateGatewayConfig)

	browse := v1.Group("/concepts", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, conceptprivileges.ViewConceptDictionary))
	browse.Get("/sets/:uuid/members", h.ListSetMembers)
	browse.Get("/", h.ListConcepts)
	browse.Get("/classes", h.ListConceptClasses)
	browse.Get("/datatypes", h.ListConceptDatatypes)

	seed := v1.Group("/concepts", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, conceptprivileges.SeedConceptDictionary))
	seed.Post("/seed/classes", h.SeedConceptClasses)
	seed.Post("/seed/datatypes", h.SeedConceptDatatypes)
	seed.Post("/seed/concepts", h.SeedConcepts)
	seed.Post("/seed/reference-sources", h.SeedConceptReferenceSources)
	seed.Post("/seed/reference-terms", h.SeedConceptReferenceTerms)
	seed.Post("/seed/names", h.SeedConceptNames)
	seed.Post("/seed/descriptions", h.SeedConceptDescriptions)
	seed.Post("/seed/numerics", h.SeedConceptNumerics)
	seed.Post("/seed/answers", h.SeedConceptAnswers)
	seed.Post("/seed/sets", h.SeedConceptSets)
	seed.Post("/seed/reference-maps", h.SeedConceptReferenceMaps)
}

// RegisterAPIRoutes exposes gateway config management and seed routes on
// /v1/api for the CLI. API-key auth sets IsSuperAdmin=true, bypassing
// RequirePrivilege.
func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository, m.cfg.BaseURL, m.cfg.HospitalID, m.cfg.APIKey != "", m.configFilePath)
	g := v1api.Group("/concepts")

	g.Get("/gateway/config", h.GetGatewayConfig)
	g.Put("/gateway/config", h.UpdateGatewayConfig)

	g.Get("/sets/:uuid/members", h.ListSetMembers)
	g.Get("/", h.ListConcepts)
	g.Get("/classes", h.ListConceptClasses)
	g.Get("/datatypes", h.ListConceptDatatypes)

	g.Post("/seed/classes", h.SeedConceptClasses)
	g.Post("/seed/datatypes", h.SeedConceptDatatypes)
	g.Post("/seed/concepts", h.SeedConcepts)
	g.Post("/seed/reference-sources", h.SeedConceptReferenceSources)
	g.Post("/seed/reference-terms", h.SeedConceptReferenceTerms)
	g.Post("/seed/names", h.SeedConceptNames)
	g.Post("/seed/descriptions", h.SeedConceptDescriptions)
	g.Post("/seed/numerics", h.SeedConceptNumerics)
	g.Post("/seed/answers", h.SeedConceptAnswers)
	g.Post("/seed/sets", h.SeedConceptSets)
	g.Post("/seed/reference-maps", h.SeedConceptReferenceMaps)
}
