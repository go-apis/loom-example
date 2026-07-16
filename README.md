# loom-example

A two-service, event-sourced mini system demonstrating
[Loom](https://github.com/go-apis/loom) — schema extraction, the `.loom`
SDL, the generated system map, and cross-service drift detection — on top of
[go-apis/eventsourcing](https://github.com/go-apis/eventsourcing).

## The domain

Two services, one business loop:

1. **orders** — `PlaceOrder` creates an `Order` and publishes **OrderPlaced**
2. **billing** — consumes `OrderPlaced`, raises an `Invoice` (same aggregate
   id as the order); `MarkInvoicePaid` publishes **InvoicePaid**
3. **orders** — consumes `InvoicePaid` and ships the order

Along the way it exercises most of the library's shapes: a sourced aggregate
with snapshot config (`Order`), one without (`Invoice`), an internal
projector maintaining a read model (`OrderSummary`), external sagas on both
sides of the bus, private vs published (`@publish`) events, and foreign-event
redeclarations that consume a *subset* of the owner's payload.

Nothing here needs to run — extraction is static analysis. The services
compile, which is all Loom requires.

## The generated artifacts (committed for browsing)

- [`schemas/orders.loom`](schemas/orders.loom),
  [`schemas/billing.loom`](schemas/billing.loom) — extracted schemas in the
  Loom SDL
- [`docs/`](docs/README.md) — the system map: per-service pages, the
  [cross-service topology](docs/topology.md) (GitHub renders the mermaid),
  the [event catalog](docs/catalog.md), and the
  [drift report](docs/drift.md)

## Regenerate

```sh
go run github.com/go-apis/loom/cmd/loom@latest extract --dir orders  --service orders  --out schemas/orders.loom
go run github.com/go-apis/loom/cmd/loom@latest extract --dir billing --service billing --out schemas/billing.loom
go run github.com/go-apis/loom/cmd/loom@latest docs --schemas schemas --out docs
```

## Try the drift detector

Billing redeclares `OrderPlaced` with only the fields it needs. Break the
contract on purpose — in `billing/data/events/orders.go`, change

```go
TotalCents int64 `json:"total_cents"`
```

to `string`, re-run the two `extract`/`docs` commands above, and
`docs/drift.md` reports:

> ⚠️ billing: OrderPlaced.total_cents is string locally but integer at the
> owner

That check has no runtime equivalent today — a drifted redeclaration
silently decodes as a zero value.
