# Get order

Get order returns one order by its ID. It handles `GET /orders/{id}`. It reads the Orders table with `GetItem` on the `id` key and does not change data. Customers use it to track the status of an order.

The function uses a strongly consistent read. A customer sees a status change from Process payment immediately.

The function compares the `customer_id` of the order with the `sub` claim of the token. A customer can read only their own orders. An admin can read any order. If the order does not exist or belongs to a different customer, the function returns 404 Not Found. It does not return 403 Forbidden, so a caller cannot find which order IDs exist.

The response has the same fields as the Create order response, and also `inventory_status` after Update inventory has run. The function name is `order-processing-get-order`. Its role grants only `dynamodb:GetItem` on the `orders` table.
