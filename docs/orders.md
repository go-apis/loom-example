# orders

## Aggregates

| aggregate | kind | snapshot | project |
|---|---|---|---|
| Order | sourced | every=5 | yes |
| OrderSummary | holder |  | yes |

### Order commands

| command | emits |
|---|---|
| CancelOrder | OrderCancelled |
| PlaceOrder | OrderPlaced |
| ShipOrder | OrderShipped |

## Handlers

| handler | kind | group | execution | chunked | subscribes / handles | dispatches | projects |
|---|---|---|---|---|---|---|---|
| billingSaga | saga | external | async |  | InvoicePaid | ShipOrder |  |
| orderSummaryProjector | projector | internal | in-transaction |  | OrderCancelled, OrderPlaced, OrderShipped |  | OrderSummary |

## Events

| event | published | emitted by | consumers |
|---|---|---|---|
| OrderCancelled |  | Order | orders/orderSummaryProjector |
| OrderPlaced | yes | Order | billing/ordersSaga, orders/orderSummaryProjector |
| OrderShipped |  | Order | orders/orderSummaryProjector |

## Consumed foreign events

| event | from |
|---|---|
| InvoicePaid | billing |

## Flow

```mermaid
flowchart LR
  subgraph orders
    orders_agg_Order[(Order)]
    orders_agg_OrderSummary[(OrderSummary)]
    orders_h_billingSaga[billingSaga]
    orders_h_orderSummaryProjector([orderSummaryProjector])
  end
  orders_agg_Order -- OrderCancelled --> orders_h_orderSummaryProjector
  orders_agg_Order -- OrderPlaced --> orders_h_orderSummaryProjector
  orders_agg_Order -- OrderShipped --> orders_h_orderSummaryProjector
  orders_h_billingSaga -- ShipOrder --> orders_agg_Order
  orders_h_orderSummaryProjector --> orders_agg_OrderSummary
```
