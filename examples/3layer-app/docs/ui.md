# UI components

The UI components are the visible pages and parts of the Frontend. The Router renders them for the current URL. They use React for the structure and behavior, and Tailwind CSS for the style.

The main pages are:

- Catalog: a product list with search, and a product details page
- Cart: the items, the quantities and the cart total
- Checkout: the delivery and payment data, and the order confirmation
- Order history and order status for the signed-in Customer
- Sign-in and registration forms

The UI components do not call the Backend API. They select the data that they show from the Redux store. When the Customer does an action, for example "add to cart", they dispatch an action to the Redux store.

Each page also shows the loading and error states that the Redux store records. Thus a slow or failed API call gives a clear message on the page, not an empty screen.
