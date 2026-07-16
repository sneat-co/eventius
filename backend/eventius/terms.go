package eventius

import (
	"time"

	"github.com/crediterra/money"
	"github.com/strongo/decimal"
)

// PrepayMode mirrors paymentus.PrepayMode: optional | required.
type PrepayMode string

const (
	// PrepayOptional means prepayment is optional.
	PrepayOptional PrepayMode = "optional"
	// PrepayRequired means prepayment is required.
	PrepayRequired PrepayMode = "required"
)

// Terms is the effective payment terms resolved for a booking occurrence.
// It mirrors paymentus.PaymentTerms field-for-field (import decision:
// eventius/backend does not import paymentus to keep the pure domain layer
// free of cross-module dependencies; field names and types are identical so
// the host adapter can map between them without reflection).
//
// Two-part pricing: Total for n participants = PerAsset + PerPerson×n.
type Terms struct {
	PerAsset  money.Amount `json:"perAsset"`
	PerPerson money.Amount `json:"perPerson"`
	Prepay    PrepayMode   `json:"prepay"`
	Deadline  *time.Time   `json:"deadline,omitempty"`
}

// Total returns PerAsset + PerPerson×n. n <= 0 returns PerAsset only.
func (t Terms) Total(n int) money.Amount {
	nn := int64(n)
	if nn < 0 {
		nn = 0
	}
	curr := t.PerAsset.Currency
	if curr == "" {
		curr = t.PerPerson.Currency
	}
	total := int64(t.PerAsset.Value) + int64(t.PerPerson.Value)*nn
	return money.Amount{Currency: curr, Value: decimal.Decimal64p2(total)}
}
