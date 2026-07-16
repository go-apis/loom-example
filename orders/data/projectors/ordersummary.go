package projectors

import (
	"context"

	"orders/data/aggregates"
	"orders/data/events"

	"github.com/go-apis/eventsourcing/es"
)

// orderSummaryProjector runs in the aggregate's own transaction (internal
// group) and keeps the OrderSummary read model current.
type orderSummaryProjector struct {
	es.BaseProjector `es:"group=internal"`
}

func (p *orderSummaryProjector) OrderPlaced(ctx context.Context, summary *aggregates.OrderSummary, data *events.OrderPlaced) error {
	summary.Status = data.Status
	summary.CustomerId = data.CustomerId
	summary.TotalCents = data.TotalCents
	summary.Currency = data.Currency
	summary.ItemCount = len(data.Items)
	return nil
}

func (p *orderSummaryProjector) OrderShipped(ctx context.Context, summary *aggregates.OrderSummary, data *events.OrderShipped) error {
	summary.Status = data.Status
	return nil
}

func (p *orderSummaryProjector) OrderCancelled(ctx context.Context, summary *aggregates.OrderSummary, data *events.OrderCancelled) error {
	summary.Status = data.Status
	return nil
}

func NewOrderSummaryProjector() es.IsProjector {
	return &orderSummaryProjector{}
}
