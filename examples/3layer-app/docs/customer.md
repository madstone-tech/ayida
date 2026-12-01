# Customer

A Customer is a shopper who uses the storefront in a web browser. A Customer can also search products, sign in, and track the status of each order.

The Customer interacts only with the Frontend over HTTPS. The browser loads the single-page application, and the Router opens the page for each URL. The Customer never connects to the Backend API or the database directly.

A visitor can browse the catalog without an account. To place an order or see order history, the Customer must register and sign in with an email address and a password.
