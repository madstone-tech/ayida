# User pool

The User pool holds the accounts of customers and admins. It is a Cognito User Pool. A person signs in to it and gets a JWT. The client sends this JWT as a bearer token on each API request.

The API Gateway uses the User pool as its authorizer. On every route, it validates the token signature, the expiry time and the app client ID. No Lambda function calls the User pool directly. The functions read the identity of the caller from the token claims.

The User pool has two groups:

| Group | Members | Permissions |
|-------|---------|-------------|
| `customers` | Customers | Create, read and list their own orders |
| `admins` | Admins | Read and list all orders, cancel orders |

The `sub` claim of a customer token is the `customer_id` of their orders. The CloudFormation logical ID is `UserPool`.
