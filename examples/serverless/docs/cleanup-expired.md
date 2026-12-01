# Clean up expired orders

Clean up expired orders cancels the orders that nobody paid in time. Without it, abandoned orders stay `pending` forever. The `CleanupSchedule` rule runs it every hour.

Create order sets `expires_at` to 24 hours after `created_at`. The function queries the `by-status` index for orders with status `pending` and an `expires_at` before the current time. For each order, it sets `status` to `canceled` with a conditional `UpdateItem`.

The condition requires the status `pending`. If Process payment marks the order `paid` during the run, the condition fails and the function skips the order. Thus the cleanup never cancels an order that was paid while it ran.

The cleanup also cancels orders that Create order stored but could not send to the queue. If there are more expired orders than one run can process in time, the next run continues the work. The function name is `order-processing-cleanup-expired-orders`.
