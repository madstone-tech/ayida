# Event processors

The Event processors are three Lambda functions that do the slow work for each new order. Each function has its own queue. The Order events topic copies each new order to all three queues, so every function sees every order. No caller waits for them, so they can call external services and retry without a delay for the customer.

| Function | Work | External service |
|----------|------|------------------|
| Process payment | Charges the order | Payment provider |
| Update inventory | Reserves stock | Inventory service |
| Send notification | Emails the customer | Email provider |

Each function runs Go on `provided.al2` (arm64) with 512 MB of memory and a timeout of 60 seconds. Payment processing needs the larger memory. Lambda scales the functions on demand. Process payment has a reserved concurrency of 10.

| Variable | Description | Source |
|----------|-------------|--------|
| `ORDERS_TABLE` | DynamoDB table name | CloudFormation |
| `DLQ_URL` | URL of the Dead-letter queue | CloudFormation |
| `PAYMENT_SECRET_NAME` | Name of the Payment provider secret | Static |
| `EMAIL_SECRET_NAME` | Name of the Email provider secret | Static |
| `LOG_LEVEL` | Logging verbosity | Static |

The functions need `dynamodb:GetItem` and `UpdateItem` on the `orders` table. Each function needs `sqs:ReceiveMessage`, `DeleteMessage` and `GetQueueAttributes` on its own queue only. They read the secrets `payment-provider-key` and `email-provider-key`. Each function role grants only what that function uses.

The functions report partial batch failures to SQS, so only failed messages come back. A failure in one function does not stop the other two, because each one reads its own copy of the order. After 3 failed receives, a message goes to the Dead-letter queue. Idempotency keys prevent duplicate work. Each log entry has a correlation ID.
