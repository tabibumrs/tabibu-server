package privileges

import pkg "github.com/Nexus-Labs-254/Tabibu-Server/pkg/privileges"

const (
	Read  = "orders:read"
	Write = "orders:write"
)

func init() {
	pkg.Register(
		pkg.Info{Privilege: Read, Description: "Read lab, pharmacy, and procedure orders", Module: "orders"},
		pkg.Info{Privilege: Write, Description: "Create and update orders", Module: "orders"},
	)
}
