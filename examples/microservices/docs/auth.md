# Auth middleware

The Auth middleware is the first component that a request reaches in the Gateway. It is a Lua plugin that validates the JWT in the `Authorization` header.

## Checks

- The signature of the token, against the signing keys in the Gateway configuration.
- The expiry time of the token.
- The issuer and the audience claims.
- The scopes of the token, against the path prefix of the request.

The User API issues the tokens at login and gives new tokens through `RefreshToken`. The Auth middleware does not call the User API for each request. It validates the token locally and keeps no session state.

## Result

When the token is valid, the middleware adds the user ID and the client ID to the request. Then it sends the request to the Router.

When the token is missing, expired or not valid, the middleware returns HTTP 401. When the scopes do not permit the path, it returns HTTP 403. In both cases, the request stops at the Gateway.
