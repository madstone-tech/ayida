# Services

The Services hold the business logic of the Backend API. The HTTP handlers call them for each request. They make all decisions about the catalog, orders and payments.

There are three areas of logic:

- Catalog logic: lists, searches and creates products, and keeps the stock up to date.
- Ordering logic: creates an order from the cart items, calculates the total, decreases the stock and changes the order status.
- Payment logic: integrates with the payment provider and records the payment result on the order.

Before a Service changes data, it gives the input to the Validators. If the Validators find an error, the Service stops and returns the error to the HTTP handlers.

The Services use the Repositories for all data access. They do not write SQL. An order and its stock change occur in one database transaction. Thus a failure does not leave a paid order without stock, or stock without an order.
