# Order Service

The Order Service manages the complete order lifecycle, from creation to fulfillment. The orders team owns it.

## Responsibilities

- Create and validate orders.
- Manage the order status.
- Coordinate payment processing.
- Reserve inventory for each order.

## Structure

The service has two containers. The Order API holds the business logic and exposes it over gRPC. The Order DB stores the orders and the status history in PostgreSQL.

## Order lifecycle

| Status | Event |
|---|---|
| Pending | `order.created` |
| Paid | `order.paid` |
| Shipped | `order.shipped` |
| Delivered | `order.delivered` |

A customer can cancel an order only while it is pending.

## Relations

The apps reach the service through the Gateway on `/api/orders/*`. The service asks the User Service for the ordering user. It tells the Notification Service about each status change through events, and it calls the Notifier directly for immediate messages. When the User Service deletes a user, the Order Service anonymizes the orders of that user.
