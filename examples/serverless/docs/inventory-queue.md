# Inventory queue

The Inventory queue holds a copy of each new order for Update inventory. The Order events topic sends the copy. A Lambda event source mapping polls the queue and invokes Update inventory with batches of up to 10 messages.

The queue keeps the stock reservation independent of the payment. When the Inventory service is down, its messages wait here, and payments and emails continue. When the service is available again, Update inventory processes the waiting orders.

SQS delivers each message at least once. The Inventory service ignores repeated requests for the same order ID, so a second delivery is safe. When the function reports a message as failed, the message becomes visible again after the visibility timeout of 6 minutes. This is six times the function timeout of 60 seconds. After 3 failed receives, the redrive policy moves the message to the Dead-letter queue.

The queue name is `order-processing-inventory-queue`. The CloudFormation logical ID is `InventoryQueue`.
