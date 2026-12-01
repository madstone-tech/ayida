# Orders table

The Orders table is the single store of record for orders and their status. It is the DynamoDB table `orders` with on-demand capacity. DynamoDB encrypts the data at rest. DynamoDB Streams is enabled on the table.

| Attribute | Description |
|-----------|-------------|
| `id` | Partition key, order UUID |
| `customer_id` | Customer who placed the order |
| `items`, `total`, `currency` | Order content and amount |
| `status` | `pending`, `paid`, `payment_failed` or `canceled` |
| `inventory_status` | `reserved` or `out_of_stock` |
| `created_at`, `created_date` | Creation time (ISO 8601) and day |
| `expires_at` | Time after which an unpaid order expires |

Three global secondary indexes support the queries:

| Index | Keys | Used by |
|-------|------|---------|
| `by-customer` | `customer_id`, `created_at` | List orders |
| `by-day` | `created_date`, `created_at` | List orders, Generate daily report |
| `by-status` | `status`, `expires_at` | Clean up expired orders |

Create order writes new items. Get order and List orders read them. Cancel order, Process payment, Update inventory and Clean up expired orders update them. Updates to `status` use condition expressions, so one function cannot overwrite the change of another function. The CloudFormation logical ID is `OrdersTable`.
