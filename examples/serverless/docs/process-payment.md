# Process payment

Process payment charges each new order. The Order processing queue triggers it with batches of up to 10 messages. It is the only function that moves money, so it has the strictest limits.

For each message, the function does these steps:

1. Read the order from the Orders table. Skip the order if its status is not `pending`.
2. Get the API key from Secrets Manager. The function reads it once at cold start.
3. Create a payment intent at the Payment provider, with `order_id` as the idempotency key.
4. Set `status` to `paid` or `payment_failed` with `UpdateItem`.

The function needs the message fields `order_id`, `amount` and `payment_method_id`. It also uses `customer_id` and `currency`.

A declined card is a final result. The function sets `payment_failed` and does not retry. A timeout or a 5xx error from the provider is temporary. The function adds the message to the batch item failures, and SQS delivers it again. After 3 failed receives, the message goes to the Dead-letter queue. The idempotency key makes sure that a retry does not charge two times.

The reserved concurrency of 10 limits the parallel calls to the Payment provider. The function name is `order-processing-process-payment`, with entry point `bootstrap`. It logs to `/aws/lambda/order-processing-process-payment`. X-Ray records a subsegment for each provider call. The custom metrics are `PaymentsProcessed`, `PaymentsFailed` and `PaymentAmount`.
