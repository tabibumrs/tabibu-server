// Package files is the one upload store every module shares — avatars,
// image galleries, patient documents, attachments and logos, all in the
// polymorphic `files` table keyed by (resource_table, resource_id). Owning
// modules declare their file-carrying tables with registry.Register (kinds,
// cardinality, accepted types, privileges); this module owns the table and
// the routes, and other modules reach it through files.Service in their own
// Deps (e.g. inventory's ?include=images).
package files

import (
	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/files/handlers"
	"github.com/tabibumrs/tabibu-server/modules/files/repo"
)

type Service = repo.Repository

type Module struct {
	repo.Repository
	auth module.AuthDeps
}

var _ Service = (*Module)(nil)

func New(deps module.Deps) *Module {
	return &Module{
		Repository: repo.New(deps.DB, deps.Store),
		auth:       deps.Auth,
	}
}

func (m *Module) Name() string { return "files" }

// Service returns the cross-module interface. Other modules depend on this,
// never on *Module directly.
func (m *Module) Service() Service { return m.Repository }

// RegisterRoutes mounts /v1/files. Every route is authenticated; which
// privilege each needs depends on the owning resource's registry entry, so
// handlers check it per request instead of a group-level RequirePrivilege.
// (The global CheckFileSize middleware in cmd/server.go already enforces
// storage.max_upload_bytes on uploads.)
func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.auth.RBAC)
	// The content route is what <img src> points at on web, where no
	// Authorization header can be sent — it also takes ?token=.
	v1.Group("/files", middlewares.TokenFromQuery(), m.auth.Middleware).Get("/:id/content", h.GetFileContent)

	g := v1.Group("/files", m.auth.Middleware)
	g.Get("/", h.ListFiles)   // ?resource_table=&resource_id=&kind=
	g.Post("/", h.UploadFile) // multipart: file, resource_table, resource_id, kind?, caption?, is_primary?
	g.Get("/resources", h.ListResources)
	g.Get("/:id", h.GetFile)
	g.Put("/:id", h.UpdateFile)
	g.Delete("/:id", h.DeleteFile)
}

// RegisterAPIRoutes implements module.APIModule — the CLI's seeder uploads
// through these. The API key is the authorization boundary (nil checker).
func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository, nil)
	g := v1api.Group("/files")
	g.Get("/", h.ListFiles)
	g.Post("/", h.UploadFile)
	g.Get("/resources", h.ListResources)
	g.Delete("/:id", h.DeleteFile)
}
