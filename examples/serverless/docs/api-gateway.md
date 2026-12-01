# API Gateway

The API Gateway is the public entry point of the Order Processing API. Customers and admins send HTTPS requests to it. It invokes one API handler function for each route.

| Route | Function |
|-------|----------|
| `POST /orders` | Create order |
| `GET /orders/{id}` | Get order |
| `GET /orders` | List orders |
| `DELETE /orders/{id}` | Cancel order |

A Cognito authorizer protects every route. Before the API Gateway invokes a function, the authorizer validates the bearer token (JWT) against the User pool. If the token is missing or not valid, the API Gateway returns 401 Unauthorized. The function does not run.

The routes use Lambda proxy integration. The function sets the HTTP status code and the body of each response. The API Gateway passes the token claims to the function, so the function knows the caller and the group.

The `prod` stage limits traffic to 100 requests per second, with a burst of 200. Above this limit, the API Gateway returns 429 Too Many Requests. The CloudFormation logical ID is `OrdersApi`.
