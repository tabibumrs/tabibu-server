package privileges

import pkg "github.com/tabibumrs/tabibu-server/pkg/privileges"

const (
	Read   = "forms:read"
	Write  = "forms:write"
	Manage = "forms:manage"
)

func init() {
	pkg.Register(
		pkg.Info{Privilege: Read, Description: "View form definitions and submitted form instances", Module: "forms"},
		pkg.Info{Privilege: Write, Description: "Submit and update form instances", Module: "forms"},
		pkg.Info{Privilege: Manage, Description: "Create, edit, and retire form definitions", Module: "forms"},
	)
}
