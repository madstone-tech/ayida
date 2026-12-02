# Dead-letter queue

The Dead-letter queue keeps the order messages that the event processors could not process. Without it, a bad message would retry forever and block other work.

The Payment queue, the Inventory queue and the Notification queue all use this queue. The redrive policy of each queue moves a message here after 3 failed receives. Usually the cause is a message that is not valid, or an external service that is down for a long time. The queue keeps messages for 14 days.

A CloudWatch alarm monitors the queue depth. When one or more messages arrive, the alarm notifies the orders team. To recover:

1. Find the error in the CloudWatch Logs of the function. Use the correlation ID of the message.
2. Correct the cause of the error.
3. Redrive the messages to their source queues. SQS returns each message to the queue that it came from, so only the function that failed processes it again.

All consumers are idempotent, so a redrive does not charge an order two times. The event processors get the queue URL from the `DLQ_URL` environment variable. The CloudFormation logical ID is `OrderProcessingDLQ`.
