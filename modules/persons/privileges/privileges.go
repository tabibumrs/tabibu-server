package privileges

import pkg "github.com/Nexus-Labs-254/Tabibu-Server/pkg/privileges"

const (
	Read  = "persons:read"
	Write = "persons:write"
)

func init() {
	pkg.Register(
		pkg.Info{Privilege: Read, Description: "Read person demographic records", Module: "persons"},
		pkg.Info{Privilege: Write, Description: "Create and update person records", Module: "persons"},
	)
}
