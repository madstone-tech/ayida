# List orders

List orders returns one page of orders. It handles `GET /orders` and reads the Orders table with `Query`. It never uses `Scan`, so the cost of a request does not increase with the table size.

The group of the caller selects the index:

- For a customer, the function queries the `by-customer` index with the `sub` claim. The newest order comes first.
- For an admin, the function queries the `by-day` index. The `date` parameter selects the day (default today). The optional `status` parameter filters the result.

| Parameter | Description |
|-----------|-------------|
| `limit` | Orders for each page, 20 by default, 100 maximum |
| `next_token` | Token from the previous page |
| `date` | Day in `YYYY-MM-DD` format, admins only |
| `status` | Status filter, admins only |

When more orders exist, the response contains a `next_token`. The function makes this token from the DynamoDB `LastEvaluatedKey`. A `next_token` that is not valid returns 400 Bad Request. The function name is `order-processing-list-orders`.
