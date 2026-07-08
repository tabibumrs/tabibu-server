package privileges

import pkg "github.com/Nexus-Labs-254/Tabibu-Server/pkg/privileges"

const (
	Read  = "patients:read"
	Write = "patients:write"
)

func init() {
	pkg.Register(
		pkg.Info{Privilege: Read, Description: "Read patient records and demographics", Module: "patients"},
		pkg.Info{Privilege: Write, Description: "Register new patients and update patient records", Module: "patients"},
	)
}
