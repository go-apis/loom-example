package aggregates

import (
	"context"
	"fmt"
	"time"

	"billing/data/commands"
	"billing/data/events"

	"github.com/go-apis/eventsourcing/es"
	"github.com/google/uuid"
)

const (
	StatusRaised = "raised"
	StatusPaid   = "paid"
)

// Invoice shares its aggregate id with the order it bills (1:1), so saga
// redeliveries converge on the same invoice instead of raising duplicates.
type Invoice struct {
	es.BaseAggregateSourced

	Status      string     `json:"status"`
	CustomerId  uuid.UUID  `json:"customer_id"`
	AmountCents int64      `json:"amount_cents"`
	Currency    string     `json:"currency"`
	RaisedAt    time.Time  `json:"raised_at"`
	PaidAt      *time.Time `json:"paid_at"`
}

func (a *Invoice) HandleRaiseInvoice(ctx context.Context, cmd *commands.RaiseInvoice) error {
	// Redelivery after the invoice exists: nothing to do.
	if a.Status != "" {
		return nil
	}
	return a.Apply(ctx, &events.InvoiceRaised{
		Status:      StatusRaised,
		CustomerId:  cmd.CustomerId,
		AmountCents: cmd.AmountCents,
		Currency:    cmd.Currency,
		RaisedAt:    time.Now(),
	})
}

func (a *Invoice) HandleMarkInvoicePaid(ctx context.Context, cmd *commands.MarkInvoicePaid) error {
	if a.Status != StatusRaised {
		return fmt.Errorf("cannot pay invoice %s in status %q", a.Id, a.Status)
	}
	return a.Apply(ctx, &events.InvoicePaid{
		Status: StatusPaid,
		PaidAt: time.Now(),
	})
}

func NewInvoice() *Invoice {
	return &Invoice{}
}
