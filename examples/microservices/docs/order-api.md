# Order API

The Order API is a Go service that holds all order logic. It exposes gRPC methods for order creation, status, cancellation and history. The Rate limiter forwards `/api/orders/*` requests to it.

## gRPC methods

- `CreateOrder(CreateOrderRequest)` - Create a new order.
- `GetOrder(GetOrderRequest)` - Get an order by ID.
- `UpdateOrderStatus(UpdateStatusRequest)` - Update the order status.
- `CancelOrder(CancelRequest)` - Cancel a pending order.
- `ListUserOrders(ListRequest)` - Get the orders of a user.

## Dependencies

- The Order DB, over SQL, for all order data.
- The User API, over gRPC, to look up the ordering user.
- The Notifier, over gRPC, for immediate notifications.

## Events

| Direction | Event | Meaning |
|---|---|---|
| Published | `order.created` | New order placed |
| Published | `order.paid` | Payment confirmed |
| Published | `order.shipped` | Order shipped |
| Published | `order.delivered` | Order delivered |
| Consumed | `user.deleted` | Anonymize the orders of the user |

The Order API publishes an event only after the database transaction commits.

## Failure and operation

When the User API is not available, `CreateOrder` fails and stores no order. A failed call to the Notifier does not fail the order. Production runs three replicas on the services node.
