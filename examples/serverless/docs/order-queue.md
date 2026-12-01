# Order processing queue

The Order processing queue separates order intake from the slow order work. Create order sends one message for each new order. The API can then reply before the payment, the stock reservation and the email are complete.

Three event processors consume the queue: Process payment, Update inventory and Send notification. A Lambda event source mapping polls the queue and invokes each function with a batch of messages.

In this model, the three functions read the same queue. SQS gives each message to one consumer only, so each function receives only part of the orders. A production system gives each function its own queue. An SNS topic or an EventBridge rule then sends a copy of each order to all three queues.

The message body has these fields:

| Field | Description |
|-------|-------------|
| `order_id` | Order ID, also the idempotency key |
| `customer_id` | Customer who placed the order |
| `customer_email` | Address for the confirmation email |
| `items` | Product IDs and quantities |
| `amount` | Order total |
| `currency` | Currency code |
| `payment_method_id` | Payment method to charge |

SQS delivers each message at least once, so each consumer must be idempotent. When a function reports a message as failed, the message becomes visible again after the visibility timeout of 6 minutes. After 3 failed receives, the redrive policy moves the message to the Dead-letter queue.

The queue name is `order-processing-queue`. The CloudFormation logical ID is `OrderProcessingQueue`.
