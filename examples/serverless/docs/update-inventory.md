# Update inventory

Update inventory reserves stock for each new order, so the system does not sell the same unit two times. The Order processing queue triggers it.

For each message, the function sends the order ID and the `items` list to the Inventory service over HTTPS. It signs the request with its IAM role. Then it writes the result to the `inventory_status` attribute of the order with `UpdateItem`:

- `reserved`: the service holds stock for all items.
- `out_of_stock`: the service returned 409 Conflict for one or more items.

The function does not change `status`. Payment and stock reservation are independent steps. An `out_of_stock` result is final. The function records it and does not retry. The daily report shows the number of these orders.

If the Inventory service is not available or does not reply in time, the function reports the message as a batch item failure. SQS then delivers the message again. After 3 failed receives, the message goes to the Dead-letter queue. The Inventory service ignores repeated requests for the same order ID, so a retry is safe.

The function name is `order-processing-update-inventory`. It runs with 512 MB of memory and a timeout of 60 seconds.
