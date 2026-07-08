package privileges

import pkg "github.com/Nexus-Labs-254/Tabibu-Server/pkg/privileges"

const (
	Read  = "clinical:read"
	Write = "clinical:write"
)

func init() {
	pkg.Register(
		pkg.Info{Privilege: Read, Description: "Read clinical notes, diagnoses, and observations", Module: "clinical"},
		pkg.Info{Privilege: Write, Description: "Create and update clinical records", Module: "clinical"},
	)
}
