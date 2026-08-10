package messaging

import "github.com/tabibumrs/tabibu-server/modules/persons/models"

// PersonUpdatedEvent is the payload published on TopicPersonUpdates —
// embeds the full Person, mirroring modules/patients/messaging's own
// publishUpdate (full Patient embedded in its realtime Data) so a
// subscribing module never needs a follow-up GET just to see what changed.
type PersonUpdatedEvent struct {
	Action string        `json:"action"` // "updated" — the only action published today
	Person models.Person `json:"person"`
}
