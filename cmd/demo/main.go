// Command demo runs both services in one process against Postgres and
// drives the full loop: place an order, watch billing raise the invoice off
// the bus, pay it, watch the order ship.
//
//	docker compose up -d
//	go run ./cmd/demo
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/go-apis/loom"

	"github.com/go-apis/loom-example/billing"
	billinggen "github.com/go-apis/loom-example/billing/loomgen"
	"github.com/go-apis/loom-example/orders"
	ordersgen "github.com/go-apis/loom-example/orders/loomgen"
)

func main() {

	url := os.Getenv("PG_URL")
	if url == "" {
		url = "postgres://postgres:mysecret@localhost:5432/postgres"
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel() // Stop both services before closing their shared pool.

	bus := loom.NewMemoryBus()
	ordersCli := must(loom.New(loom.Config{DB: pool, Bus: bus, Registry: orders.NewRegistry()}))
	billingCli := must(loom.New(loom.Config{DB: pool, Bus: bus, Registry: billing.NewRegistry()}))

	check(ordersCli.Migrate(ctx))
	check(billingCli.Migrate(ctx))
	check(ordersCli.Start(ctx, 200*time.Millisecond))
	check(billingCli.Start(ctx, 200*time.Millisecond))

	orderID := uuid.New()
	fmt.Println("→ PlaceOrder", orderID)
	check(ordersCli.Dispatch(ctx, &ordersgen.PlaceOrder{
		CommandBase: loom.CommandBase{AggregateID: orderID, Namespace: "demo"},
		CustomerId:  uuid.New(),
		Currency:    "USD",
		Items: []ordersgen.OrderItem{
			{Sku: "widget", Quantity: 3, PriceCents: 500},
			{Sku: "gadget", Quantity: 1, PriceCents: 2500},
		},
	}))

	invoice := waitFor(ctx, "billing raised the invoice (via the bus)", func() (any, bool) {
		state, _, err := billingCli.Load(ctx, "Invoice", "demo", orderID)
		if err != nil {
			return nil, false
		}
		inv := state.(*billinggen.Invoice)
		return inv, inv.Status == "raised"
	})
	fmt.Printf("  invoice: %+v\n", invoice)

	fmt.Println("→ MarkInvoicePaid")
	check(billingCli.Dispatch(ctx, &billinggen.MarkInvoicePaid{
		CommandBase: loom.CommandBase{AggregateID: orderID, Namespace: "demo"},
	}))

	order := waitFor(ctx, "orders shipped it (via the bus)", func() (any, bool) {
		state, _, err := ordersCli.Load(ctx, "Order", "demo", orderID)
		if err != nil {
			return nil, false
		}
		o := state.(*ordersgen.Order)
		return o, o.Status == "shipped"
	})
	fmt.Printf("  order: %+v\n", order)

	summary := waitFor(ctx, "the read model caught up", func() (any, bool) {
		entity, err := ordersCli.Entity(ctx, "OrderSummary", "demo", orderID)
		if err != nil || entity == nil {
			return nil, false
		}
		s := entity.(*ordersgen.OrderSummary)
		return s, s.Status == "shipped"
	})
	if summary.(*ordersgen.OrderSummary).TotalCents != 4000 {
		log.Fatalf("unexpected total: %+v", summary)
	}
	fmt.Printf("  summary: %+v\n", summary)
	fmt.Println("done ✔")
}

func waitFor(ctx context.Context, what string, cond func() (any, bool)) any {
	fmt.Println("… waiting:", what)
	for ctx.Err() == nil {
		if v, ok := cond(); ok {
			return v
		}
		time.Sleep(100 * time.Millisecond)
	}
	log.Fatalf("timed out waiting for %s", what)
	return nil
}

func must[T any](v T, err error) T {
	check(err)
	return v
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
