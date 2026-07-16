package sagas

import (
	"context"

	"orders/data/commands"
	"orders/data/events"

	"github.com/go-apis/eventsourcing/es"
)

// billingSaga ships the order once billing confirms payment (group=external
// — the trigger event arrives off the bus). The invoice aggregate id is the
// order id, so evt.AggregateId addresses the order directly.
type billingSaga struct {
	es.BaseSaga `es:"group=external"`
}

func (s *billingSaga) InvoicePaid(ctx context.Context, evt *es.Event, data *events.InvoicePaid) ([]es.Command, error) {
	return []es.Command{
		&commands.ShipOrder{
			BaseCommand:          es.BaseCommand{AggregateId: evt.AggregateId},
			BaseNamespaceCommand: es.BaseNamespaceCommand{Namespace: evt.Namespace},
		},
	}, nil
}

func NewBillingSaga() es.IsSaga {
	return &billingSaga{}
}
