# Customer

A customer is a shopper who buys products through the Order Processing API. The customer uses a client application that calls the API Gateway over HTTPS.

First, the customer signs in to the User pool. Each request then carries the bearer token (JWT) that the User pool issues. The API Gateway rejects a request that has no valid token.

A customer in the `customers` group can do these operations:

- Create an order with `POST /orders`.
- Read the status of one order with `GET /orders/{id}`.
- List their own orders with `GET /orders`.

A customer can see only their own orders. A customer cannot cancel an order through the API. After the system accepts an order, the customer gets a confirmation email from the Email provider.
