# loom-example

Two services built schema-first on [Loom](https://github.com/go-apis/loom):
**orders** and **billing**, wired into one business loop —

1. `PlaceOrder` → **OrderPlaced** (published)
2. billing's `raiseOnOrder` process reacts off the bus → `RaiseInvoice`
   (the invoice reuses the order's aggregate id)
3. `MarkInvoicePaid` → **InvoicePaid** (published)
4. orders' `shipOnPayment` process reacts → `ShipOrder`

with a projection maintaining an `OrderSummary` read model along the way.

Everything starts from the schemas — [`orders/schema/orders.loom`](orders/schema/orders.loom)
and [`billing/schema/billing.loom`](billing/schema/billing.loom). The
`loomgen/` packages and the handler stubs were emitted by `loom generate`;
the business logic in `order.go`, `invoice.go`, `shiponpayment.go`,
`raiseonorder.go` is the only hand-written code.

## Run it

```sh
docker compose up -d      # postgres on :5432
go run ./cmd/demo
```

```
→ PlaceOrder 6b9c…
… waiting: billing raised the invoice (via the bus)
  invoice: &{Status:raised AmountCents:4000 Currency:USD …}
→ MarkInvoicePaid
… waiting: orders shipped it (via the bus)
  order: &{Status:shipped …}
  summary: &{Status:shipped TotalCents:4000 …}
done ✔
```

## The loop, when you change the schema

Add a subscription or a command to a `.loom` file, then:

```sh
version=$(go list -m -f '{{.Version}}' github.com/go-apis/loom)
go run github.com/go-apis/loom/cmd/loom@"$version" generate --dir orders
go build ./...            # compile errors are the to-do list
```

Use `./smoke.sh` against a disposable PostgreSQL database (`PG_URL`, or the
Compose default) to check **both** generated services against the CLI pinned
by `go.mod`, compile, and verify shipping and the 4000-cent total. This writes
demo events.

Generated code regenerates; your stub files are never touched.

## Things worth noticing

- **Contracts are enforced at runtime**: a handler emitting an event its
  command doesn't declare, or a process dispatching an undeclared command,
  is an error — the schema cannot lie about the topology.
- **Correlation ids survive the bus**: every event in the loop, in both
  services, carries the correlation id minted at `PlaceOrder`.
- **Duplicate deliveries converge**: processes dedup by envelope identity,
  and the invoice-per-order-id pattern makes redeliveries idempotent.
- **Failures park loudly**: a reaction that keeps failing lands in
  `loom_dead_letters`, never in silence.
