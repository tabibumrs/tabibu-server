package privileges

import pkg "github.com/Nexus-Labs-254/Tabibu-Server/pkg/privileges"

const (
	ManageExtensions = "admin:extensions:manage"
	ViewExtensions   = "admin:extensions:view"
)

func init() {
	pkg.Register(
		pkg.Info{Privilege: ManageExtensions, Description: "Install, configure, and remove extensions", Module: "extension"},
		pkg.Info{Privilege: ViewExtensions, Description: "List and inspect installed extensions", Module: "extension"},
	)
}
