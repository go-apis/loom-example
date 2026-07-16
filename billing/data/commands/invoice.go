package commands

import (
	"github.com/go-apis/eventsourcing/es"
	"github.com/google/uuid"
)

type RaiseInvoice struct {
	es.BaseCommand
	es.BaseNamespaceCommand

	CustomerId  uuid.UUID `json:"customer_id" format:"uuid" required:"true"`
	AmountCents int64     `json:"amount_cents" required:"true"`
	Currency    string    `json:"currency" required:"true"`
}

type MarkInvoicePaid struct {
	es.BaseCommand
	es.BaseNamespaceCommand
}
