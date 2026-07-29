package messaging

const (
	// TopicUserUpdates/TopicRoleUpdates carry realtime.UpdatePayload-shaped
	// JSON for the generic realtime channel (design.md §22 item 2). Action is
	// discriminated inside the payload ("created"/"updated"/"retired"), so
	// every user- or role-related realtime event reuses these same two
	// topics rather than minting a new one per action.
	TopicUserUpdates = "admin.users.updates"
	TopicRoleUpdates = "admin.roles.updates"
	TopicAuditLogged = "audit.logged"
)
