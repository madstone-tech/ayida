# Payment queue

The Payment queue holds a copy of each new order for Process payment. The Order events topic sends the copy. A Lambda event source mapping polls the queue and invokes Process payment with batches of up to 10 messages.

Process payment has a reserved concurrency of 10, so at most 10 batches are in progress at a time. When orders arrive faster, they wait in the queue. The Payment provider then never gets more parallel calls than it allows.

SQS delivers each message at least once, so Process payment must be idempotent. It uses `order_id` as the idempotency key at the Payment provider. When the function reports a message as failed, the message becomes visible again after the visibility timeout of 6 minutes. This is six times the function timeout of 60 seconds. After 3 failed receives, the redrive policy moves the message to the Dead-letter queue.

The queue name is `order-processing-payment-queue`. The CloudFormation logical ID is `PaymentQueue`.
