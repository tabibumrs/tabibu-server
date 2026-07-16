package privileges

import pkg "github.com/tabibumrs/tabibu-server/pkg/privileges"

const (
	Read  = "billing:read"
	Write = "billing:write"
)

func init() {
	pkg.Register(
		pkg.Info{Privilege: Read, Description: "Read invoices, payments, and billing records", Module: "billing"},
		pkg.Info{Privilege: Write, Description: "Create and update billing records and process payments", Module: "billing"},
	)
}
