# HTTP handlers

The HTTP handlers are the entry point of the API container. The Client calls them over HTTPS with JSON bodies. They are the only component that knows about HTTP.

For each request, a handler does these steps:

1. It identifies the caller from the credentials and makes sure that the caller has permission for the operation.
2. It decodes the JSON body and validates the input, for example mandatory fields, field formats and the `{id}` path parameter.
3. It calls the applicable business service.
4. It writes the result as a JSON response with the correct HTTP status code.

If the credentials are not valid, the handler returns `401 Unauthorized`. If the validation fails, it returns `400 Bad Request` and does not call a business service. If a user does not exist, it returns `404 Not Found`. For all other errors, it returns `500 Internal Server Error` without internal details in the body.

## Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/users` | GET | List all users |
| `/api/v1/users/{id}` | GET | Get user by ID |
| `/api/v1/users` | POST | Create new user |
| `/api/v1/users/{id}` | PUT | Update user |
| `/api/v1/users/{id}` | DELETE | Delete user |
