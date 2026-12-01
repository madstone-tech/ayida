# HTTP handlers

The HTTP handlers implement the REST endpoints of the Backend API. Each handler decodes the JSON request, calls the applicable Services, and encodes the result as a JSON response. The Middleware has already authenticated the request.

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/v1/products` | List products |
| `GET` | `/api/v1/products/{id}` | Get product details |
| `POST` | `/api/v1/products` | Create a product (admin only) |
| `POST` | `/api/v1/orders` | Create an order |
| `GET` | `/api/v1/orders/{id}` | Get the order status |
| `GET` | `/api/v1/users/{id}/orders` | List the orders of a user |
| `POST` | `/api/v1/auth/login` | User login |
| `POST` | `/api/v1/auth/register` | User registration |
| `POST` | `/api/v1/auth/refresh` | Refresh the token |

The handlers contain no business rules. They change errors from the Services into HTTP status codes. Invalid input gives `400`, and a forbidden action gives `403`. An unknown ID gives `404`, and every other error gives `500`.
