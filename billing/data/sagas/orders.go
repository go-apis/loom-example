package sagas

import (
	"context"

	"billing/data/commands"
	"billing/data/events"

	"github.com/go-apis/eventsourcing/es"
)

// ordersSaga raises an invoice for every placed order (group=external — the
// trigger arrives off the bus). The invoice reuses the order's aggregate id.
type ordersSaga struct {
	es.BaseSaga `es:"group=external"`
}

func (s *ordersSaga) OrderPlaced(ctx context.Context, evt *es.Event, data *events.OrderPlaced) ([]es.Command, error) {
	return []es.Command{
		&commands.RaiseInvoice{
			BaseCommand:          es.BaseCommand{AggregateId: evt.AggregateId},
			BaseNamespaceCommand: es.BaseNamespaceCommand{Namespace: evt.Namespace},
			CustomerId:           data.CustomerId,
			AmountCents:          data.TotalCents,
			Currency:             data.Currency,
		},
	}, nil
}

func NewOrdersSaga() es.IsSaga {
	return &ordersSaga{}
}
