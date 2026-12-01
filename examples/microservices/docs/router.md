# Router

The Router receives validated requests from the Auth middleware. It selects the backend service for each request from the path and the headers. Then it sends the request to the Rate limiter, which checks the quota before the backend call.

## Routes

| Path | Target container | Service | Purpose |
|---|---|---|---|
| `/api/users/*` | User API | User Service | User management |
| `/api/orders/*` | Order API | Order Service | Order management |
| `/api/notifications/*` | Notifier | Notification Service | Notification preferences |

## Headers

The Router reads the `Accept-Version` header to select the API version of the backend method. A request without this header gets the current version.

## Errors

A path that matches no route gets HTTP 404. The Router does not call the backend services itself. The Rate limiter makes all backend calls. Thus all calls go through the quota check and the circuit breaker.
