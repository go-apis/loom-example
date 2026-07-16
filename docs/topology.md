# Cross-service topology

Aggregates `[(name)]`, handlers `[name]`, bus events `{{name}}`. Edge labels are events (aggregate→handler) and commands (handler→aggregate).

```mermaid
flowchart LR
  subgraph billing
    billing_agg_Invoice[(Invoice)]
    billing_h_ordersSaga[ordersSaga]
  end
  subgraph orders
    orders_agg_Order[(Order)]
    orders_agg_OrderSummary[(OrderSummary)]
    orders_h_billingSaga[billingSaga]
    orders_h_orderSummaryProjector([orderSummaryProjector])
  end
  billing_bus_InvoicePaid{{InvoicePaid}}
  orders_bus_OrderPlaced{{OrderPlaced}}
  billing_agg_Invoice --> billing_bus_InvoicePaid
  billing_bus_InvoicePaid --> orders_h_billingSaga
  orders_agg_Order -- OrderCancelled --> orders_h_orderSummaryProjector
  orders_agg_Order --> orders_bus_OrderPlaced
  orders_bus_OrderPlaced --> billing_h_ordersSaga
  orders_agg_Order -- OrderPlaced --> orders_h_orderSummaryProjector
  orders_agg_Order -- OrderShipped --> orders_h_orderSummaryProjector
  billing_h_ordersSaga -- RaiseInvoice --> billing_agg_Invoice
  orders_h_billingSaga -- ShipOrder --> orders_agg_Order
  orders_h_orderSummaryProjector --> orders_agg_OrderSummary
```
