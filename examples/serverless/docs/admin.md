# Admin

An admin is a member of the orders team who supports customers and manages orders. The admin calls the API Gateway over HTTPS with a bearer token (JWT) from the User pool.

The admin account is in the `admins` group of the User pool. The API handlers read the group from the token claims. Only this group can do these operations:

- List the orders of all customers with `GET /orders`.
- Read any order with `GET /orders/{id}`.
- Cancel an order with `DELETE /orders/{id}`.

An admin can cancel an order only while its status is `pending`. For other statuses, the API returns 409 Conflict. The admin also reads the daily report metrics and gets the alarms of the Dead-letter queue.
