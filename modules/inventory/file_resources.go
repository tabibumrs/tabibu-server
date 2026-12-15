package inventory

import (
	"github.com/tabibumrs/tabibu-server/modules/files/registry"
	"github.com/tabibumrs/tabibu-server/modules/inventory/privileges"
)

// Stock items, drugs and orderables each carry a photo gallery (packaging,
// equipment, the procedure room) — the primary photo is what lists show.
// Drugs also take leaflets/SPCs as documents.
func init() {
	gallery := map[string]registry.KindSpec{registry.KindGallery: registry.ImageSet}
	registry.Register("inventory_items", registry.Resource{Read: privileges.Read, Write: privileges.Write, Kinds: gallery})
	registry.Register("orderables", registry.Resource{Read: privileges.Read, Write: privileges.Write, Kinds: gallery})
	registry.Register("drugs", registry.Resource{
		Read:  privileges.Read,
		Write: privileges.Write,
		Kinds: map[string]registry.KindSpec{
			registry.KindGallery:  registry.ImageSet,
			registry.KindDocument: registry.DocumentSet,
		},
	})
}
