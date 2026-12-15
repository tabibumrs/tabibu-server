package patients

import (
	"github.com/tabibumrs/tabibu-server/modules/files/registry"
	"github.com/tabibumrs/tabibu-server/modules/patients/privileges"
)

// A patient's chart carries outside documents — referral letters, external
// lab and imaging reports, signed consent forms — and clinical photos.
func init() {
	registry.Register("patients", registry.Resource{
		Read:  privileges.ViewPatients,
		Write: privileges.ManagePatients,
		Kinds: map[string]registry.KindSpec{
			registry.KindDocument: registry.DocumentSet,
			registry.KindGallery:  registry.ImageSet,
		},
	})
}
