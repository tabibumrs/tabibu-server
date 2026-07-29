package privileges

import pkg "github.com/tabibumrs/tabibu-server/pkg/privileges"

const (
	ViewPatients   = "patients:read"
	ManagePatients = "patients:write"
)

func init() {
	pkg.Register(
		pkg.Info{Privilege: ViewPatients, Description: "Read patient records and demographics", Module: "patients"},
		pkg.Info{Privilege: ManagePatients, Description: "Register new patients and update patient records", Module: "patients"},
	)
}
