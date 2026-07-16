package events

import (
	"time"

	"github.com/go-apis/eventsourcing/es"
	"github.com/google/uuid"
)

// OrderItem is a line on an order, shared by the OrderPlaced payload and the
// order state.
type OrderItem struct {
	Sku        string `json:"sku" required:"true"`
	Name       string `json:"name" required:"true"`
	Quantity   int    `json:"quantity" required:"true"`
	PriceCents int64  `json:"price_cents" required:"true"`
}

// OrderPlaced is this service's integration event: published to the bus,
// consumed by billing to raise the invoice.
type OrderPlaced struct {
	es.BaseEvent `es:"publish"`

	Status     string       `json:"status" required:"true"`
	CustomerId uuid.UUID    `json:"customer_id" format:"uuid" required:"true"`
	Items      []*OrderItem `json:"items" required:"true"`
	TotalCents int64        `json:"total_cents" required:"true"`
	Currency   string       `json:"currency" required:"true"`
	PlacedAt   time.Time    `json:"placed_at" required:"true"`
}

// OrderShipped and OrderCancelled stay private to this service: no publish
// tag, so they never cross the bus.

type OrderShipped struct {
	Status    string    `json:"status"`
	ShippedAt time.Time `json:"shipped_at"`
}

type OrderCancelled struct {
	Status      string    `json:"status"`
	CancelledAt time.Time `json:"cancelled_at"`
}
