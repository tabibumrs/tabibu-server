package handlers

import (
	"encoding/json"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/websocket"
	gorillaws "github.com/gorilla/websocket"
	"github.com/tabibumrs/tabibu-server/modules/admin/privileges"
	"github.com/tabibumrs/tabibu-server/pkg/cron"
	"github.com/tabibumrs/tabibu-server/pkg/metrics"
)

// metricsSnapshot is the first frame a metrics socket receives: current
// figures (with the slow-route/table rankings), the recent history for
// charts, and every background job's state.
type metricsSnapshot struct {
	metrics.Snapshot
	History []metrics.Point `json:"history"`
	Jobs    []cron.JobState `json:"jobs"`
}

type wsFrame struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

// MetricsWS streams the server's health to an admin over one WebSocket.
// GET /v1/admin/metrics/ws?token=<jwt>, gated by admin:system:view.
//
// Frames (server → client, {"type","data"}):
//   - "snapshot" once on connect — metricsSnapshot.
//   - "tick" every second — metrics.Snapshot (slow lists once a minute),
//     plus "point" every 10 s when a chart-history point was recorded.
//   - "job" whenever a background job starts or finishes — cron.JobState.
//
// The sampler is shared and reference-counted (pkg/metrics.Live), so it
// only runs while at least one admin has this socket open.
func (h *Handler) MetricsWS(c *pine.Ctx) error {
	if err := h.authorizeWS(c, privileges.ViewSystem); err != nil {
		return err
	}

	wsHandler := websocket.New(func(conn *websocket.Conn, _ *pine.Ctx) {
		snap, history, ticks, unsubscribeTicks := metrics.Live.Subscribe()
		defer unsubscribeTicks()

		// Job transitions arrive on the job's own goroutine; hand them to
		// this connection's single writer without ever blocking the job.
		jobs := make(chan cron.JobState, 8)
		unsubscribeJobs := cron.Jobs.Subscribe(func(s cron.JobState) {
			select {
			case jobs <- s:
			default:
			}
		})
		defer unsubscribeJobs()

		write := func(frame any) bool {
			data, err := json.Marshal(frame)
			if err != nil {
				return true
			}
			return conn.Conn.WriteMessage(gorillaws.TextMessage, data) == nil
		}
		if !write(wsFrame{Type: "snapshot", Data: metricsSnapshot{
			Snapshot: snap,
			History:  history,
			Jobs:     cron.Jobs.Snapshot(),
		}}) {
			return
		}

		// Inbound frames are ignored; reading only detects the client
		// going away (and keeps gorilla's control-frame handling running).
		closed := make(chan struct{})
		go func() {
			defer close(closed)
			for {
				if _, _, err := conn.Conn.ReadMessage(); err != nil {
					return
				}
			}
		}()

		// The one writer for this connection — gorilla connections don't
		// allow concurrent writes.
		for {
			select {
			case <-closed:
				return
			case msg, ok := <-ticks:
				if !ok {
					return
				}
				if conn.Conn.WriteMessage(gorillaws.TextMessage, msg) != nil {
					return
				}
			case s := <-jobs:
				if !write(wsFrame{Type: "job", Data: s}) {
					return
				}
			}
		}
	}, tokenAuthedWS)
	return wsHandler(c)
}
