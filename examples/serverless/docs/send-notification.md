# Send notification

Send notification emails an order confirmation to the customer after the system accepts the order. The Order processing queue triggers it.

For each message, the function does these steps:

1. Get the API key from Secrets Manager. The function reads it once at cold start.
2. Make the confirmation email from the order ID, the items and the total.
3. Send the email request to the Email provider over HTTPS, to the `customer_email` address of the message.

The call is asynchronous. The provider accepts the request and delivers the email later. The function does not wait for the delivery and does not write to the Orders table.

If the provider returns an error or 429 Too Many Requests, the function reports the message as failed. SQS then delivers the message again. After 3 failed receives, the message goes to the Dead-letter queue. The function sends the order ID as the message key to the provider, so a retry does not send a second email.

The function name is `order-processing-send-notification`. It runs with 512 MB of memory and a timeout of 60 seconds.
