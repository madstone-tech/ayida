# Frontend

The Frontend is the presentation tier of the E-Commerce Platform. The browser of the Customer loads it over HTTPS. After the first load, it changes pages in the browser without a full page reload.

The Frontend supplies these features:

- Product browsing and search
- Shopping cart management
- User authentication (sign-in and registration)
- Order placement and tracking

The code is written in TypeScript and has three components:

| Component | Technology | Responsibility |
|---|---|---|
| Router | React Router | Selects the page for the current URL |
| UI components | React, Tailwind CSS | Show the catalog, cart and checkout pages |
| Redux store | Redux Toolkit | Keeps the state and calls the Backend API |

The Frontend contains no business rules. The Backend API makes all decisions about prices, stock and orders. The Frontend sends all requests to the Backend API as HTTPS/JSON calls, and only the Redux store makes these calls. If the Backend API is not available, the pages show an error message, and the cart stays in the browser until the Customer tries again.
