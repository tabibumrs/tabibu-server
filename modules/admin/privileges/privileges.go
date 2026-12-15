package privileges

import pkg "github.com/tabibumrs/tabibu-server/pkg/privileges"

const (
	ManageUsers          = "admin:users:manage"
	ViewUsers            = "admin:users:view"
	ManageRoles          = "admin:roles:manage"
	ViewRoles            = "admin:roles:view"
	ManageDepartments    = "admin:departments:manage"
	ManageResourceAccess = "admin:resources:manage"
	ViewLogs             = "admin:logs:view"
	ViewAuditLogs        = "admin:audit:view"
	ManageInstallation   = "admin:installation:manage"
	ViewSystem           = "admin:system:view"
)

func init() {
	pkg.Register(
		pkg.Info{Privilege: ManageUsers, Description: "Create users, reset passwords, activate/deactivate accounts", Module: "admin"},
		pkg.Info{Privilege: ViewUsers, Description: "List and retrieve user records", Module: "admin"},
		pkg.Info{Privilege: ManageRoles, Description: "Create roles and manage privilege assignments", Module: "admin"},
		pkg.Info{Privilege: ViewRoles, Description: "List and retrieve roles and their privileges", Module: "admin"},
		pkg.Info{Privilege: ManageDepartments, Description: "Create, update, and retire departments", Module: "admin"},
		pkg.Info{Privilege: ManageResourceAccess, Description: "Restrict records and manage per-record access grants", Module: "admin"},
		pkg.Info{Privilege: ViewLogs, Description: "Stream the server's own log files over WebSocket", Module: "admin"},
		pkg.Info{Privilege: ViewAuditLogs, Description: "Receive realtime audit-log broadcasts", Module: "admin"},
		pkg.Info{Privilege: ManageInstallation, Description: "Edit facility identity details (name, location, currency, country)", Module: "admin"},
		pkg.Info{Privilege: ViewSystem, Description: "View server health — host and process metrics, database pool, background jobs", Module: "admin"},
	)
}
