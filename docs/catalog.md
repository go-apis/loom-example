# Event catalog

## InvoicePaid

- **owner:** billing
- **published to bus:** true
- **emitted by:** Invoice
- **consumed by:** orders/billingSaga (saga, async)

| field | type | required |
|---|---|---|
| paid_at | string (date-time) | yes |
| status | string | yes |

## InvoiceRaised

- **owner:** billing
- **published to bus:** false
- **emitted by:** Invoice

| field | type | required |
|---|---|---|
| amount_cents | integer |  |
| currency | string |  |
| customer_id | string (uuid) |  |
| raised_at | string (date-time) |  |
| status | string |  |

## OrderCancelled

- **owner:** orders
- **published to bus:** false
- **emitted by:** Order
- **consumed by:** orders/orderSummaryProjector (projector, in-transaction)

| field | type | required |
|---|---|---|
| cancelled_at | string (date-time) |  |
| status | string |  |

## OrderPlaced

- **owner:** orders
- **published to bus:** true
- **emitted by:** Order
- **consumed by:** billing/ordersSaga (saga, async); orders/orderSummaryProjector (projector, in-transaction)

| field | type | required |
|---|---|---|
| currency | string | yes |
| customer_id | string (uuid) | yes |
| items | array of any, nullable | yes |
| placed_at | string (date-time) | yes |
| status | string | yes |
| total_cents | integer | yes |

## OrderShipped

- **owner:** orders
- **published to bus:** false
- **emitted by:** Order
- **consumed by:** orders/orderSummaryProjector (projector, in-transaction)

| field | type | required |
|---|---|---|
| shipped_at | string (date-time) |  |
| status | string |  |

