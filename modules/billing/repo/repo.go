package repo

import (
	"context"
	"errors"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/billing/models"
	"github.com/tabibumrs/tabibu-server/modules/orders"
	"github.com/tabibumrs/tabibu-server/modules/visits"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

type Repository interface {
	GenerateBill(ctx context.Context, claims auth.Claims, req models.GenerateBillRequest) (models.BillWithItems, error)
	// GetBill eager-loads bill items — bill items are as static as an
	// order once generated. Deliberately excludes transactions/
	// payment_events (a documented future on-demand-fetch deferral).
	GetBill(ctx context.Context, id int64) (models.BillWithItems, error)
	ListBills(ctx context.Context, filters models.ListBillsFilters, p listquery.Params) (listquery.Page[models.Bill], error)
	GetBillingSummary(ctx context.Context) (models.BillingSummary, error)
	RecordPayment(ctx context.Context, claims auth.Claims, billID int64, req models.CreatePaymentRequest) (models.RecordPaymentResponse, error)
	ListProviders(ctx context.Context) ([]models.PaymentProvider, error)
}

// ErrVisitNotFound is returned by GenerateBill when req.VisitID doesn't
// resolve via visits.Service.
var ErrVisitNotFound = errors.New("billing: visit not found")

// ErrBillAlreadyExists is returned by GenerateBill when a non-voided bill
// already exists for the target visit — one bill per visit.
var ErrBillAlreadyExists = errors.New("billing: bill already exists for this visit")

// ErrBillNotFound is returned by GetBill/RecordPayment when the target row
// doesn't exist or is voided.
var ErrBillNotFound = errors.New("billing: bill not found")

// ErrProviderNotSupported is returned by RecordPayment when req.Provider
// doesn't resolve to an active payment_providers row.
var ErrProviderNotSupported = errors.New("billing: provider not supported")

// ErrOverpayment is returned by RecordPayment when req.Amount exceeds the
// bill's outstanding balance (total_amount - paid_amount).
var ErrOverpayment = errors.New("billing: amount exceeds outstanding balance")

var _ Repository = (*Repo)(nil)

type Repo struct {
	db     *gorm.DB
	orders orders.Service
	visits visits.Service
}

func New(d *db.DB, ordersService orders.Service, visitsService visits.Service) *Repo {
	return &Repo{db: d.ORM, orders: ordersService, visits: visitsService}
}
