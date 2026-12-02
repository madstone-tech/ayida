# Notification queue

The Notification queue holds a copy of each new order for Send notification. The Order events topic sends the copy. A Lambda event source mapping polls the queue and invokes Send notification with batches of up to 10 messages.

The Email provider limits the number of requests for each second. The event source mapping sets a maximum concurrency of 5, so a peak of new orders does not cause many 429 Too Many Requests errors. The extra messages wait in the queue.

SQS delivers each message at least once. Send notification gives the order ID to the provider as the message key, so a second delivery does not send a second email. When the function reports a message as failed, the message becomes visible again after the visibility timeout of 6 minutes. This is six times the function timeout of 60 seconds. After 3 failed receives, the redrive policy moves the message to the Dead-letter queue.

The queue name is `order-processing-notification-queue`. The CloudFormation logical ID is `NotificationQueue`.
