# Order events topic

The Order events topic separates order intake from the slow order work. Create order publishes one message for each new order. The API can then reply before the payment, the stock reservation and the email are complete.

Three work steps need every order: Process payment, Update inventory and Send notification. A single SQS queue would give each message to one consumer only. The topic copies each message to three queues instead, one for each function:

| Subscription | Queue | Consumer |
|--------------|-------|----------|
| SQS | Payment queue | Process payment |
| SQS | Inventory queue | Update inventory |
| SQS | Notification queue | Send notification |

Each subscription uses raw message delivery, so the queue gets the published JSON without an SNS envelope. The message has these fields:

| Field | Description |
|-------|-------------|
| `order_id` | Order ID, also the idempotency key |
| `customer_id` | Customer who placed the order |
| `customer_email` | Address for the confirmation email |
| `items` | Product IDs and quantities |
| `amount` | Order total |
| `currency` | Currency code |
| `payment_method_id` | Payment method to charge |

To add a new work step, add a queue and subscribe it to the topic. Create order does not change. The access policy of each queue lets only this topic send messages to it.

The topic name is `order-processing-order-events`. The CloudFormation logical ID is `OrderEventsTopic`.
