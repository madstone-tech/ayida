# Email provider

The Email provider is a third-party service that delivers transactional email. The Order Processing API uses it to send order confirmation emails to customers.

Send notification calls the provider API over HTTPS. The call is asynchronous. The provider accepts the request immediately and delivers the email later. Send notification does not wait for the delivery result.

The API key is in Secrets Manager as `email-provider-key`. The provider limits the request rate and returns 429 Too Many Requests above the limit. Send notification then reports the message as failed, and SQS delivers it again later. The provider records bounces and delivery failures in its own dashboard. The Order Processing API does not process them.
