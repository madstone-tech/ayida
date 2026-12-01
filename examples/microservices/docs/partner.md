# Third-party integrator

A third-party integrator is a partner system that calls the public API, for example a marketplace or a logistics platform. It sends HTTPS requests to the Gateway, the same as the customer apps.

Each partner has its own credentials and its own rate limits. The partner gets a client ID and uses its credentials to get a JWT from the User API. The Auth middleware validates this token for each call.

The Rate limiter applies the limit of that partner, separate from the customer traffic. A partner that goes above its limit gets HTTP 429. It must wait for the time in the `Retry-After` header before it sends the next request.
