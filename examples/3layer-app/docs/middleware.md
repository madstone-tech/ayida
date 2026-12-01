# Middleware

The Middleware is the first code that each request meets in the Backend API. It uses the Chi middleware chain. It does the checks that apply to all endpoints, before a request gets to the HTTP handlers.

The Middleware does these steps, in this sequence:

1. Logging: it records the method, the path, the status code and the duration of each request.
2. CORS: it accepts browser requests only from the origin of the Frontend.
3. JWT authentication: it reads the bearer token, verifies the signature and the expiry, and adds the user ID to the request context.

Public endpoints, for example the product list, login and registration, do not need a token. For all other endpoints, a missing or expired token gives the response `401 Unauthorized`. The Middleware then stops the request. The Redux store of the Frontend sends these requests to the Middleware. The Middleware passes only accepted requests to the HTTP handlers.
