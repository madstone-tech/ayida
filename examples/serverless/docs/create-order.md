# Create order

Create order is the only path for a new order into the system. It handles `POST /orders`. It makes sure that the Orders table and the Order processing queue both get the order.

The function does these steps:

1. Parse and validate the request body.
2. Make a new order ID (UUID) and set `expires_at` to 24 hours after `created_at`.
3. Write the order with `PutItem` and status `pending`.
4. Send one message to the Order processing queue.
5. Return 201 Created with `id`, `status`, `customer_id`, `items`, `total` and `created_at`.

| Request field | Type | Required |
|---------------|------|----------|
| `customer_id` | string | Yes |
| `items` | array of `product_id` (string) and `quantity` (integer) | Yes |
| `shipping_address` | object | No |

Errors:

- 400 Bad Request: the body is not valid or a required field is missing.
- 409 Conflict: an order with the same idempotency key already exists.
- 500 Internal Server Error: DynamoDB or SQS failed.

If `SendMessage` fails after `PutItem`, the order stays `pending` without a message. Clean up expired orders cancels it after it expires.

The function name is `order-processing-create-order`, with entry point `bootstrap`. It needs `ORDERS_TABLE` and `PROCESSING_QUEUE_URL`. It logs to `/aws/lambda/order-processing-create-order`, sends X-Ray traces and publishes the custom metric `OrdersCreated`.
