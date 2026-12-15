package persons

import (
	"context"

	"github.com/tabibumrs/tabibu-server/modules/files/registry"
	patientsprivileges "github.com/tabibumrs/tabibu-server/modules/patients/privileges"
	"github.com/tabibumrs/tabibu-server/modules/persons/privileges"
	"gorm.io/gorm"
)

// A person carries one avatar (mirrored into persons.photo_url, so every
// existing photo_url reader keeps working) and any number of identity
// documents — ID card and insurance card scans, birth certificates.
func init() {
	registry.Register("persons", registry.Resource{
		Read:  privileges.Read,
		Write: privileges.Write,
		// Anyone who may see the patient may see their photo and ID scans.
		ReadAlso: []string{patientsprivileges.ViewPatients},
		Kinds: map[string]registry.KindSpec{
			registry.KindAvatar:   registry.SingleImage,
			registry.KindDocument: registry.DocumentSet,
		},
		OnSingleSet: func(ctx context.Context, tx *gorm.DB, personID, kind, url string) error {
			if kind != registry.KindAvatar {
				return nil
			}
			var photo any
			if url != "" {
				photo = url
			}
			return tx.WithContext(ctx).Table("persons").Where("id = ?", personID).
				Update("photo_url", photo).Error
		},
	})
}
