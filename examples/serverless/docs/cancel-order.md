# Cancel order

Cancel order stops an order before the system charges it. It handles `DELETE /orders/{id}`. Only callers in the `admins` group can use it. For other callers, it returns 403 Forbidden.

The function does not delete the item. It sets `status` to `canceled` with a conditional `UpdateItem`. The condition requires the current status `pending`. If the condition fails, the order is already paid, canceled or changed by a different function. The function then returns 409 Conflict, and the order does not change. If the order does not exist, the function returns 404 Not Found.

On success, the function returns 200 OK with the updated order. Process payment reads the status before it charges, so it does not charge a canceled order.

The item stays in the table for audit, and Generate daily report counts it. The function name is `order-processing-cancel-order`. Its role grants only `dynamodb:UpdateItem` on the `orders` table.
