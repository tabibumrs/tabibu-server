package repo

import (
	"context"
	"fmt"
	"time"
)

// GetEscalationCandidates returns unread notification targets that:
//   - received a push, SMS, or realtime delivery older than threshold
//   - have not yet received a successful or pending email delivery
//   - belong to a person with a known email address
//
// realtime is included alongside push/sms because it's a full substitute for
// push when the recipient is connected (design.md §15 item 1) — the same
// "already notified" semantics apply.
//
// Raw SQL is used here because the multi-join subquery cannot be expressed cleanly
// through GORM's query builder (§9 design.md).
func (r *Repo) GetEscalationCandidates(ctx context.Context, threshold time.Duration) ([]EscalationCandidate, error) {
	cutoff := time.Now().UTC().Add(-threshold)
	var out []EscalationCandidate
	err := r.db.ORM.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (nt.id)
		    nt.id         AS target_id,
		    nt.person_id,
		    p.email,
		    n.title,
		    n.body,
		    n.payload,
		    nt.created_at
		FROM notification_deliveries nd
		JOIN notification_targets nt ON nt.id  = nd.notification_target_id
		JOIN notifications n          ON n.id   = nt.notification_id
		JOIN persons p                ON p.id   = nt.person_id
		WHERE nd.channel IN ('push', 'sms', 'realtime')
		  AND nd.created_at < ?
		  AND nt.is_read    = false
		  AND nt.voided     = false
		  AND n.voided      = false
		  AND p.voided      = false
		  AND p.email       IS NOT NULL
		  AND p.email       != ''
		  AND NOT EXISTS (
		      SELECT 1
		      FROM notification_deliveries nd2
		      WHERE nd2.notification_target_id = nt.id
		        AND nd2.channel = 'email'
		        AND nd2.status IN ('sent', 'pending')
		  )
	`, cutoff).Scan(&out).Error
	if err != nil {
		return nil, fmt.Errorf("notifications: get escalation candidates: %w", err)
	}
	return out, nil
}
