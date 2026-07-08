package privileges

import pkg "github.com/Nexus-Labs-254/Tabibu-Server/pkg/privileges"

const (
	Read  = "inventory:read"
	Write = "inventory:write"
)

func init() {
	pkg.Register(
		pkg.Info{Privilege: Read, Description: "Read stock levels, items, and inventory records", Module: "inventory"},
		pkg.Info{Privilege: Write, Description: "Create and update inventory records and stock movements", Module: "inventory"},
	)
}
