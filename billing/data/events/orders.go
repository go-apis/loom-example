package events

import (
	"github.com/go-apis/eventsourcing/es"
	"github.com/google/uuid"
)

// OrderPlaced is produced by the orders service, redeclared here with only
// the fields billing needs (the item lines are ignored on decode).
type OrderPlaced struct {
	es.BaseEvent `es:"OrderPlaced;service=orders"`

	CustomerId uuid.UUID `json:"customer_id"`
	TotalCents int64     `json:"total_cents"`
	Currency   string    `json:"currency"`
}
