package privileges

import pkg "github.com/tabibumrs/tabibu-server/pkg/privileges"

const (
	ManageConceptGateway  = "admin:concepts:manage_gateway"
	ViewConceptGateway    = "admin:concepts:view_gateway"
	SeedConceptDictionary = "admin:concepts:seed"
	// ViewConceptDictionary gates ordinary clinical-data browsing of the
	// concept dictionary (e.g. discovering a concept set's members) — distinct
	// from the admin:concepts:* gateway/seed-administration privileges above,
	// since any authenticated clinical user needs this, not just an admin.
	ViewConceptDictionary = "concepts:view"
)

func init() {
	pkg.Register(
		pkg.Info{Privilege: ManageConceptGateway, Description: "Configure the Concept Gateway connection (base URL, hospital ID)", Module: "concepts"},
		pkg.Info{Privilege: ViewConceptGateway, Description: "View the current Concept Gateway configuration", Module: "concepts"},
		pkg.Info{Privilege: SeedConceptDictionary, Description: "Seed concept dictionary data fetched from the Concept Gateway into this installation", Module: "concepts"},
		pkg.Info{Privilege: ViewConceptDictionary, Description: "Browse the concept dictionary (e.g. concept set members)", Module: "concepts"},
	)
}
