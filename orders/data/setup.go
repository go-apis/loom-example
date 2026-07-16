package data

import (
	"context"

	"orders/data/aggregates"
	"orders/data/events"
	"orders/data/projectors"
	"orders/data/sagas"

	"github.com/go-apis/eventsourcing/es"
)

func NewClient(ctx context.Context, pcfg *es.ProviderConfig) (es.Client, error) {
	reg, err := es.NewRegistry(
		pcfg.Service,

		aggregates.NewOrder(),
		&aggregates.OrderSummary{},

		projectors.NewOrderSummaryProjector(),
		sagas.NewBillingSaga(),

		&events.OrderPlaced{},
		// Consumed from the billing service.
		&events.InvoicePaid{},
	)
	if err != nil {
		return nil, err
	}

	cli, err := es.NewClient(ctx, pcfg, reg)
	if err != nil {
		return nil, err
	}
	if err := cli.MigrateDb(ctx); err != nil {
		return nil, err
	}
	return cli, nil
}
