package events

import (
	"time"

	"github.com/go-apis/eventsourcing/es"
)

// InvoicePaid is produced by the billing service, redeclared here with only
// the field orders needs (extra payload fields are ignored on decode). The
// invoice aggregate's id is the order id, carried as evt.AggregateId.
type InvoicePaid struct {
	es.BaseEvent `es:"InvoicePaid;service=billing"`

	PaidAt time.Time `json:"paid_at"`
}
