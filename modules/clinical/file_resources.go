package clinical

import (
	"github.com/tabibumrs/tabibu-server/modules/clinical/privileges"
	"github.com/tabibumrs/tabibu-server/modules/files/registry"
)

// A clinical document (report, note, summary) carries attachments — scanned
// pages, wound photos, the PDF of an outside result it summarises.
func init() {
	registry.Register("clinical_documents", registry.Resource{
		Read:  privileges.Read,
		Write: privileges.Write,
		Kinds: map[string]registry.KindSpec{registry.KindAttachment: registry.DocumentSet},
	})
}
