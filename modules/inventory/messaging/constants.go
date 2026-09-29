package messaging

const (
	// TopicDispenseRecorded carries a just-created inventory_dispenses row
	// — its consumer (onDispenseRecorded) is what actually applies the
	// stock effect, asynchronously, so multiple app instances never race
	// on the same current_quantity row.
	TopicDispenseRecorded = "inventory.dispense.recorded"

	GroupInventoryDecrementHandler = "inventory-decrement-handler"
)
