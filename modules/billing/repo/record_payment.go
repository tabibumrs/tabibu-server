package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/billing/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"gorm.io/gorm"
)

// RecordPayment works for any active payment_providers row, not just cash —
// built generically so a future payment extension needs zero billing-module
// changes to plug in (see design notes: createTransaction/settleTransaction
// in transactions.go are the reusable seam). The cash branch calls both
// steps back-to-back and settles immediately (proposal doc Flow 1 — no
// external call). Every other active provider only gets createTransaction:
// the transaction is genuinely pending (state derivable from payment_events
// — only an "initiated" event exists), the bill stays untouched, and the
// caller (handler) responds 202 Accepted rather than erroring — there's
// simply no consumer yet to advance it further this phase.
func (r *Repo) RecordPayment(ctx context.Context, claims auth.Claims, billID int64, req models.CreatePaymentRequest) (models.RecordPaymentResponse, error) {
	var provider models.PaymentProvider
	if err := r.db.WithContext(ctx).Where("provider_name = ? AND is_active = true", req.Provider).First(&provider).Error; err != nil {
		return models.RecordPaymentResponse{}, fmt.Errorf("billing: record payment: %w", ErrProviderNotSupported)
	}

	var bill models.Bill
	if err := r.db.WithContext(ctx).Where("id = ? AND voided = false", billID).First(&bill).Error; err != nil {
		return models.RecordPaymentResponse{}, fmt.Errorf("billing: record payment: %w", ErrBillNotFound)
	}
	if req.Amount > bill.TotalAmount-bill.PaidAmount {
		return models.RecordPaymentResponse{}, fmt.Errorf("billing: record payment: %w", ErrOverpayment)
	}

	var resp models.RecordPaymentResponse
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txn, err := r.createTransaction(tx, provider.ProviderName, "bill", fmt.Sprintf("%d", billID), req.Amount)
		if err != nil {
			return err
		}
		resp.Transaction = txn

		if provider.ProviderName != "cash" {
			return nil
		}

		payment, err := r.settleTransaction(tx, txn)
		if err != nil {
			return err
		}
		resp.Payment = &payment

		newPaid := bill.PaidAmount + req.Amount
		status := enums.BillStatusPartial
		if newPaid >= bill.TotalAmount {
			status = enums.BillStatusPaid
		}
		return tx.Model(&models.Bill{}).Where("id = ?", billID).
			Updates(map[string]interface{}{"paid_amount": newPaid, "status": status}).Error
	})
	if err != nil {
		return models.RecordPaymentResponse{}, fmt.Errorf("billing: record payment: %w", err)
	}
	return resp, nil
}
