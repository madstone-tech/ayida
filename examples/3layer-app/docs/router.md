# Router

The Router is the entry point of the Frontend in the browser. When the Customer opens a URL or clicks a link, the Router selects the page to show. Then it renders the applicable UI components.

The Router uses React Router. Typical routes are:

| Route | Page |
|---|---|
| `/` | Catalog with search |
| `/products/:id` | Product details |
| `/cart` | Shopping cart |
| `/checkout` | Checkout |
| `/orders` | Order history of the signed-in Customer |
| `/login`, `/register` | Sign-in and registration |

The Router reads the URL parameters, for example the product ID, and gives them to the page. It does not load data itself. The UI components get their data from the Redux store.

The cart, checkout and order pages need a signed-in Customer. If the session is not valid, the Router sends the Customer to the sign-in page. After the sign-in, it returns the Customer to the page that was requested first.
