package aggregates

import (
	"github.com/go-apis/eventsourcing/es"
	"github.com/google/uuid"
)

// OrderSummary is the read model maintained by the order summary projector.
type OrderSummary struct {
	es.BaseAggregateHolder

	Status     string    `json:"status"`
	CustomerId uuid.UUID `json:"customer_id"`
	TotalCents int64     `json:"total_cents"`
	Currency   string    `json:"currency"`
	ItemCount  int       `json:"item_count"`
}
