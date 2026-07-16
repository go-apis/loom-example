package aggregates

import (
	"context"
	"fmt"
	"time"

	"orders/data/commands"
	"orders/data/events"

	"github.com/go-apis/eventsourcing/es"
	"github.com/google/uuid"
)

const (
	StatusPlaced    = "placed"
	StatusShipped   = "shipped"
	StatusCancelled = "cancelled"
)

// Order state is folded from events by JSON field name — event payloads
// deliberately mirror these json tags.
type Order struct {
	es.BaseAggregateSourced `es:"snapshot=5"`

	Status      string              `json:"status"`
	CustomerId  uuid.UUID           `json:"customer_id"`
	Items       []*events.OrderItem `json:"items"`
	TotalCents  int64               `json:"total_cents"`
	Currency    string              `json:"currency"`
	PlacedAt    time.Time           `json:"placed_at"`
	ShippedAt   *time.Time          `json:"shipped_at"`
	CancelledAt *time.Time          `json:"cancelled_at"`
}

func (a *Order) HandlePlaceOrder(ctx context.Context, cmd *commands.PlaceOrder) error {
	if a.Status != "" {
		return fmt.Errorf("order %s already exists (status %s)", a.Id, a.Status)
	}
	var total int64
	for _, item := range cmd.Items {
		total += item.PriceCents * int64(item.Quantity)
	}
	return a.Apply(ctx, &events.OrderPlaced{
		Status:     StatusPlaced,
		CustomerId: cmd.CustomerId,
		Items:      cmd.Items,
		TotalCents: total,
		Currency:   cmd.Currency,
		PlacedAt:   time.Now(),
	})
}

func (a *Order) HandleShipOrder(ctx context.Context, cmd *commands.ShipOrder) error {
	if a.Status != StatusPlaced {
		return fmt.Errorf("cannot ship order %s in status %q", a.Id, a.Status)
	}
	return a.Apply(ctx, &events.OrderShipped{
		Status:    StatusShipped,
		ShippedAt: time.Now(),
	})
}

func (a *Order) HandleCancelOrder(ctx context.Context, cmd *commands.CancelOrder) error {
	if a.Status != StatusPlaced {
		return fmt.Errorf("cannot cancel order %s in status %q", a.Id, a.Status)
	}
	return a.Apply(ctx, &events.OrderCancelled{
		Status:      StatusCancelled,
		CancelledAt: time.Now(),
	})
}

func NewOrder() *Order {
	return &Order{}
}
