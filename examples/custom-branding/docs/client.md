# Client

The Client is any application or developer that calls the REST API of the API Service. Examples are a web front end, a mobile app, or a script that a developer runs.

The Client sends HTTPS requests with JSON bodies to the HTTP handlers in the API container. It uses the `/api/v1/users` endpoints to list, read, create, update and delete users. It has no direct access to PostgreSQL or to the Redis cache.

The Client must send valid credentials with each request. The HTTP handlers reject a request without valid credentials with `401 Unauthorized`. The Client must also accept two other error responses. Input that is not valid gives `400 Bad Request`, and a user that does not exist gives `404 Not Found`.
