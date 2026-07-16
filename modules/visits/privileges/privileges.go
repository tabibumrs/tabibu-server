package privileges

import pkg "github.com/tabibumrs/tabibu-server/pkg/privileges"

const (
	Read  = "visits:read"
	Write = "visits:write"
)

func init() {
	pkg.Register(
		pkg.Info{Privilege: Read, Description: "Read visit and encounter records", Module: "visits"},
		pkg.Info{Privilege: Write, Description: "Create and update visit records", Module: "visits"},
	)
}
