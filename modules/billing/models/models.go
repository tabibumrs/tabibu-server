package models

import (
	"encoding/json"
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// GORM tags are present on these domain models because each one maps 1:1 to its
// DB table with no transformation needed (§13 of design.md).

type PaymentProvider struct {
	ProviderName string          `json:"provider_name" gorm:"primaryKey;column:provider_name"`
	ProviderType string          `json:"provider_type" gorm:"column:provider_type"`
	DisplayName  string          `json:"display_name" gorm:"column:display_name"`
	IsActive     bool            `json:"is_active" gorm:"column:is_active"`
	Config       json.RawMessage `json:"config" gorm:"column:config;serializer:json"`
}

func (PaymentProvider) TableName() string { return "payment_providers" }

type Bill struct {
	ID           int64            `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	BillNumber   string           `json:"bill_number" gorm:"column:bill_number"`
	PatientID    string           `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	VisitID      int64            `json:"visit_id" gorm:"column:visit_id"`
	Status       enums.BillStatus `json:"status" gorm:"column:status"`
	TotalAmount  float64          `json:"total_amount" gorm:"column:total_amount"`
	PaidAmount   float64          `json:"paid_amount" gorm:"column:paid_amount"`
	WaivedAmount float64          `json:"waived_amount" gorm:"column:waived_amount"`
	Notes        *string          `json:"notes,omitempty" gorm:"column:notes"`
	CreatedAt    time.Time        `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    *time.Time       `json:"updated_at,omitempty" gorm:"column:updated_at;autoUpdateTime"`
	Voided       bool             `json:"voided" gorm:"column:voided"`
	VoidedBy     *string          `json:"voided_by,omitempty" gorm:"column:voided_by;type:uuid"`
	DateVoided   *time.Time       `json:"date_voided,omitempty" gorm:"column:date_voided"`
	VoidReason   *string          `json:"void_reason,omitempty" gorm:"column:void_reason"`
}

func (Bill) TableName() string { return "bills" }

type BillItem struct {
	ID          int64   `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	BillID      int64   `json:"bill_id" gorm:"column:bill_id"`
	OrderID     *int64  `json:"order_id,omitempty" gorm:"column:order_id"`
	Description string  `json:"description" gorm:"column:description"`
	Quantity    float64 `json:"quantity" gorm:"column:quantity"`
	UnitPrice   float64 `json:"unit_price" gorm:"column:unit_price"`
	Subtotal    float64 `json:"subtotal" gorm:"column:subtotal"`
	Discount    float64 `json:"discount" gorm:"column:discount"`
	Total       float64 `json:"total" gorm:"column:total"`
	Voided      bool    `json:"voided" gorm:"column:voided"`
}

func (BillItem) TableName() string { return "bill_items" }

type Transaction struct {
	ID                 string          `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	Provider           string          `json:"provider" gorm:"column:provider"`
	TargetResourceID   string          `json:"target_resource_id" gorm:"column:target_resource_id"`
	TargetResourceType string          `json:"target_resource_type" gorm:"column:target_resource_type"`
	TransactionType    string          `json:"transaction_type" gorm:"column:transaction_type"`
	Amount             float64         `json:"amount" gorm:"column:amount"`
	Currency           string          `json:"currency" gorm:"column:currency"`
	Payload            json.RawMessage `json:"payload" gorm:"column:payload;serializer:json"`
	ClaimReference     *string         `json:"claim_reference,omitempty" gorm:"column:claim_reference"`
	MemberNumber       *string         `json:"member_number,omitempty" gorm:"column:member_number"`
	PreauthReference   *string         `json:"preauth_reference,omitempty" gorm:"column:preauth_reference"`
	CreatedAt          time.Time       `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt          time.Time       `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func (Transaction) TableName() string { return "transactions" }

type PaymentEvent struct {
	ID               string          `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	TransactionID    string          `json:"transaction_id" gorm:"column:transaction_id;type:uuid"`
	TargetResourceID string          `json:"target_resource_id" gorm:"column:target_resource_id"`
	EventType        string          `json:"event_type" gorm:"column:event_type"`
	Provider         string          `json:"provider" gorm:"column:provider"`
	Payload          json.RawMessage `json:"payload" gorm:"column:payload;serializer:json"`
	CreatedAt        time.Time       `json:"created_at" gorm:"column:created_at;autoCreateTime"`
}

func (PaymentEvent) TableName() string { return "payment_events" }

type Payment struct {
	ID               string    `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	TransactionID    string    `json:"transaction_id" gorm:"column:transaction_id;type:uuid"`
	TargetResourceID string    `json:"target_resource_id" gorm:"column:target_resource_id"`
	Provider         string    `json:"provider" gorm:"column:provider"`
	Status           string    `json:"status" gorm:"column:status"`
	Amount           float64   `json:"amount" gorm:"column:amount"`
	Currency         string    `json:"currency" gorm:"column:currency"`
	CreatedAt        time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt        time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func (Payment) TableName() string { return "payments" }

// GenerateBillRequest triggers bill generation from a visit's non-voided
// orders (across every encounter in the visit) — see repo.GenerateBill.
type GenerateBillRequest struct {
	VisitID int64 `json:"visit_id" pine:"required"`
}

// CreatePaymentRequest.Provider is validated against active
// payment_providers rows — any active provider is accepted, not just
// "cash" (see repo.RecordPayment's own doc comment on why this is built
// generically now).
type CreatePaymentRequest struct {
	Provider string  `json:"provider" pine:"required"`
	Amount   float64 `json:"amount" pine:"required"`
	Notes    *string `json:"notes,omitempty"`
}

// RecordPaymentResponse — Payment is nil when the transaction is left
// pending for a non-cash provider (no completion consumer exists yet this
// phase); non-nil when settled immediately (the cash path).
type RecordPaymentResponse struct {
	Transaction Transaction `json:"transaction"`
	Payment     *Payment    `json:"payment,omitempty"`
}

// BillWithItems is GetBill's response shape — bill items are as static as
// an order once generated, eager-loaded here. Deliberately does NOT include
// transactions/payment_events — that on-demand fetch is a documented future
// deferral, not built this phase.
type BillWithItems struct {
	Bill
	Items []BillItem `json:"items"`
}

// BillingSummary backs the billing screen's per-status summary cards — one
// aggregate number per bill_status_enum value.
type BillingSummary struct {
	Open      float64 `json:"open"`
	Partial   float64 `json:"partial"`
	Paid      float64 `json:"paid"`
	Waived    float64 `json:"waived"`
	Cancelled int64   `json:"cancelled"`
}

var BillSortOptions = []listquery.SortOption{
	{Field: "created_at", Type: listquery.FieldTypeDate, Label: "Date created"},
}

// ListBillsFilters — kept next to ListBillsFilterOptions so a new
// Where(...) clause in the repo query has an obvious local reminder to
// update it too.
type ListBillsFilters struct {
	Query     string
	PatientID string
	Status    enums.BillStatus
	VisitID   int64
}

var ListBillsFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by bill number"},
	{Field: "patient_id", Type: listquery.FieldTypeUUID, Label: "Filter by patient id"},
	{Field: "status", Type: listquery.FieldTypeEnum, EnumName: "bill_status", Label: "Filter by bill status"},
	{Field: "visit_id", Type: listquery.FieldTypeInt, Label: "Filter by visit id"},
}
