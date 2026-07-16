package events

import (
	"time"

	"github.com/go-apis/eventsourcing/es"
	"github.com/google/uuid"
)

// InvoiceRaised stays private to this service: no publish tag.
type InvoiceRaised struct {
	Status      string    `json:"status"`
	CustomerId  uuid.UUID `json:"customer_id"`
	AmountCents int64     `json:"amount_cents"`
	Currency    string    `json:"currency"`
	RaisedAt    time.Time `json:"raised_at"`
}

// InvoicePaid is this service's integration event: published to the bus,
// consumed by orders to ship the order.
type InvoicePaid struct {
	es.BaseEvent `es:"publish"`

	Status string    `json:"status" required:"true"`
	PaidAt time.Time `json:"paid_at" required:"true"`
}
