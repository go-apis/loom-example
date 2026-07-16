package data

import (
	"context"

	"billing/data/aggregates"
	"billing/data/events"
	"billing/data/sagas"

	"github.com/go-apis/eventsourcing/es"
)

func NewClient(ctx context.Context, pcfg *es.ProviderConfig) (es.Client, error) {
	reg, err := es.NewRegistry(
		pcfg.Service,

		aggregates.NewInvoice(),

		sagas.NewOrdersSaga(),

		&events.InvoicePaid{},
		// Consumed from the orders service.
		&events.OrderPlaced{},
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
