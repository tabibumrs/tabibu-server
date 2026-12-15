package models

import (
	"fmt"
	"time"
)

// Range is the window the dashboard compares: the current period and the
// equally long one before it (for each metric's change).
type Range struct {
	Name string    `json:"name"` // "week" | "month"
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
	// Days are the period's day starts, one per series point.
	Days []time.Time `json:"days"`
	// OffsetSecs is the server's UTC offset — per-day buckets are cut on
	// local days, not the database session's zone.
	OffsetSecs int `json:"-"`
}

// LocalDay is the SQL expression for col's local calendar day as
// "YYYY-MM-DD".
func (r Range) LocalDay(col string) string {
	return fmt.Sprintf("to_char((%s AT TIME ZONE 'UTC') + interval '%d seconds', 'YYYY-MM-DD')", col, r.OffsetSecs)
}

// Metric is one headline number: its value now, how it moved against the
// previous period (percent, nil when there's nothing to compare), and a
// per-day series across the period for its mini chart.
type Metric struct {
	Value  float64   `json:"value"`
	Change *float64  `json:"change,omitempty"`
	Series []float64 `json:"series,omitempty"`
	Unit   string    `json:"unit,omitempty"`
}

type NamedCount struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

type PatientsSection struct {
	New   Metric `json:"new"`
	Total Metric `json:"total"`
	// Flow is visits per day split into first-visit (registered that day)
	// and returning patients.
	FlowNew       []float64 `json:"flow_new"`
	FlowReturning []float64 `json:"flow_returning"`
}

type QueueSection struct {
	Waiting         Metric       `json:"waiting"`
	ByPriority      []NamedCount `json:"by_priority"`
	LongestWaitMins float64      `json:"longest_wait_mins"`
	AverageWaitMins float64      `json:"average_wait_mins"`
}

type VisitsSection struct {
	Active       Metric       `json:"active"`
	Started      Metric       `json:"started"`
	ByDepartment []NamedCount `json:"by_department"`
}

// AppointmentItem is one of today's bookings with the patient's name and
// photo inline, so the dashboard card needs no second request.
type AppointmentItem struct {
	ID           int64     `json:"id"`
	PatientID    string    `json:"patient_id"`
	GivenName    string    `json:"given_name"`
	FamilyName   string    `json:"family_name"`
	PhotoURL     *string   `json:"photo_url,omitempty"`
	Department   string    `json:"department"`
	ScheduledAt  time.Time `json:"scheduled_at"`
	DurationMins int       `json:"duration_mins"`
	Status       string    `json:"status"`
}

type AppointmentsSection struct {
	Today    Metric            `json:"today"`
	Upcoming Metric            `json:"upcoming"`
	List     []AppointmentItem `json:"list"`
	Next     *AppointmentItem  `json:"next,omitempty"`
}

type OrdersSection struct {
	Pending    Metric       `json:"pending"`
	LabPending Metric       `json:"lab_pending"`
	ByStatus   []NamedCount `json:"by_status"`
}

type BillingSection struct {
	Unpaid    Metric `json:"unpaid"`
	Collected Metric `json:"collected"`
	Billed    Metric `json:"billed"`
}

type InventorySection struct {
	LowStock Metric `json:"low_stock"`
	Expiring Metric `json:"expiring"`
	Items    Metric `json:"items"`
}

type AdminSection struct {
	ActiveUsers Metric `json:"active_users"`
	Locked      Metric `json:"locked"`
}

// Dashboard is GET /dashboard — only the sections the caller's role may see
// are present, so each role gets its own dashboard from one endpoint.
type Dashboard struct {
	Range        Range                `json:"range"`
	Patients     *PatientsSection     `json:"patients,omitempty"`
	Queue        *QueueSection        `json:"queue,omitempty"`
	Visits       *VisitsSection       `json:"visits,omitempty"`
	Appointments *AppointmentsSection `json:"appointments,omitempty"`
	Orders       *OrdersSection       `json:"orders,omitempty"`
	Billing      *BillingSection      `json:"billing,omitempty"`
	Inventory    *InventorySection    `json:"inventory,omitempty"`
	Admin        *AdminSection        `json:"admin,omitempty"`
}
