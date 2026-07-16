package commands

import (
	"orders/data/events"

	"github.com/go-apis/eventsourcing/es"
	"github.com/google/uuid"
)

type PlaceOrder struct {
	es.BaseCommand
	es.BaseNamespaceCommand

	CustomerId uuid.UUID           `json:"customer_id" format:"uuid" required:"true"`
	Items      []*events.OrderItem `json:"items" required:"true"`
	Currency   string              `json:"currency" required:"true"`
}

type ShipOrder struct {
	es.BaseCommand
	es.BaseNamespaceCommand
}

type CancelOrder struct {
	es.BaseCommand
	es.BaseNamespaceCommand
}
