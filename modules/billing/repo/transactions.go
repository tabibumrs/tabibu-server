package repo

import (
	"encoding/json"

	"github.com/google/uuid"
	"github.com/tabibumrs/tabibu-server/modules/billing/models"
	"gorm.io/gorm"
)

// createTransaction inserts the Transaction row + an "initiated"
// PaymentEvent — runs for every provider, cash or not. Deliberately generic
// to targetType/targetID (not hardcoded to bills) — a future non-bill
// target (e.g. a payroll_run) reuses this unchanged.
func (r *Repo) createTransaction(tx *gorm.DB, provider, targetType, targetID string, amount float64) (models.Transaction, error) {
	txn := models.Transaction{
		ID:                 uuid.NewString(),
		Provider:           provider,
		TargetResourceID:   targetID,
		TargetResourceType: targetType,
		TransactionType:    "payment",
		Amount:             amount,
		Currency:           "KES",
		// payload is jsonb NOT NULL — a nil RawMessage serializes to NULL
		// (the column default never applies to an explicit NULL).
		Payload: json.RawMessage(`{}`),
	}
	if err := tx.Create(&txn).Error; err != nil {
		return models.Transaction{}, err
	}
	initiated := models.PaymentEvent{
		ID:               uuid.NewString(),
		TransactionID:    txn.ID,
		TargetResourceID: txn.TargetResourceID,
		EventType:        "initiated",
		Provider:         provider,
		Payload:          json.RawMessage(`{}`),
	}
	if err := tx.Create(&initiated).Error; err != nil {
		return models.Transaction{}, err
	}
	return txn, nil
}

// settleTransaction appends a "completed" PaymentEvent and inserts the
// Payment row (status: "settled") — the same steps a future extension's
// completion webhook/consumer will call once a real non-cash provider
// exists, with zero changes needed here then. Generic to whichever
// Transaction is passed in.
func (r *Repo) settleTransaction(tx *gorm.DB, txn models.Transaction) (models.Payment, error) {
	completed := models.PaymentEvent{
		ID:               uuid.NewString(),
		TransactionID:    txn.ID,
		TargetResourceID: txn.TargetResourceID,
		EventType:        "completed",
		Provider:         txn.Provider,
		Payload:          json.RawMessage(`{}`),
	}
	if err := tx.Create(&completed).Error; err != nil {
		return models.Payment{}, err
	}
	payment := models.Payment{
		ID:               uuid.NewString(),
		TransactionID:    txn.ID,
		TargetResourceID: txn.TargetResourceID,
		Provider:         txn.Provider,
		Amount:           txn.Amount,
		Currency:         txn.Currency,
		Status:           "settled",
	}
	if err := tx.Create(&payment).Error; err != nil {
		return models.Payment{}, err
	}
	return payment, nil
}

// DeriveTransactionStatus reads a transaction_type's event log to determine
// its current state — the proposal doc's "no status column on transactions,
// state is derived from payment_events" design, implemented once here so
// it's ready before a second (non-cash) provider ever needs it.
func DeriveTransactionStatus(events []models.PaymentEvent) string {
	for _, e := range events {
		switch e.EventType {
		case "completed", "payment_received":
			return "completed"
		case "failed":
			return "failed"
		case "cancelled":
			return "cancelled"
		}
	}
	return "pending"
}
