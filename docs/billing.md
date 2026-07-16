# billing

## Aggregates

| aggregate | kind | snapshot | project |
|---|---|---|---|
| Invoice | sourced |  | yes |

### Invoice commands

| command | emits |
|---|---|
| MarkInvoicePaid | InvoicePaid |
| RaiseInvoice | InvoiceRaised |

## Handlers

| handler | kind | group | execution | chunked | subscribes / handles | dispatches | projects |
|---|---|---|---|---|---|---|---|
| ordersSaga | saga | external | async |  | OrderPlaced | RaiseInvoice |  |

## Events

| event | published | emitted by | consumers |
|---|---|---|---|
| InvoicePaid | yes | Invoice | orders/billingSaga |
| InvoiceRaised |  | Invoice |  |

## Consumed foreign events

| event | from |
|---|---|
| OrderPlaced | orders |

## Flow

```mermaid
flowchart LR
  subgraph billing
    billing_agg_Invoice[(Invoice)]
    billing_h_ordersSaga[ordersSaga]
  end
  billing_h_ordersSaga -- RaiseInvoice --> billing_agg_Invoice
```
