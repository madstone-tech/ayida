# Payment provider

The Payment provider is a third-party service that processes card payments. The Order Processing API does not store card data. It sends only a payment method ID that the provider issued to the customer before.

Process payment calls the provider over HTTPS to create a payment intent. It sends the order ID as the idempotency key. If SQS delivers a message again, the provider returns the first result and does not charge the card again.

The API key is in Secrets Manager as `payment-provider-key`. The provider limits the request rate for each account. The reserved concurrency of 10 on Process payment keeps the calls below this limit. When the provider is not available, the message goes back to the queue and Process payment tries again later.
