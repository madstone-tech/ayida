# Rate limiter

The Rate limiter is the last component in the Gateway. It protects the backend services from too many requests and stops calls to a service that fails.

## Quota check

For each request, the Rate limiter increments the counter of the client in the Rate-limit store. When the count is more than the limit of the client, it returns HTTP 429 with a `Retry-After` header. Customer apps and each partner have separate limits.

## Forwarding

When the client is in its quota, the Rate limiter calls the backend over gRPC:

- `/api/users/*` goes to the User API.
- `/api/orders/*` goes to the Order API.
- `/api/notifications/*` goes to the Notifier.

## Circuit breaking

The Rate limiter counts errors and timeouts for each backend service. When the error rate is too high, it opens the circuit. Then it returns HTTP 503 at once for that service.

After a pause, it lets a small number of test requests through. When they succeed, it closes the circuit again. This stops a slow service from holding all Gateway connections.
