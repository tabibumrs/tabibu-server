package admin

import (
	"github.com/tabibumrs/tabibu-server/modules/admin/privileges"
	"github.com/tabibumrs/tabibu-server/modules/files/registry"
)

// The installation's logo — readable by any signed-in user (it brands the
// app chrome), replaceable by installation managers.
func init() {
	registry.Register("installations", registry.Resource{
		Read:  "",
		Write: privileges.ManageInstallation,
		Kinds: map[string]registry.KindSpec{registry.KindLogo: registry.SingleImage},
	})
}
