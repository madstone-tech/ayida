# API Gateway

The API Gateway is the only public entry point to the order management system. Customers and third-party integrators send all their HTTPS requests to it. No backend service accepts traffic from the internet directly.

This gives one place for authentication, routing and rate limits. The backend services can then trust each request that they receive.

The system has two containers:

- The Gateway runs Kong Gateway with Lua plugins. It authenticates, routes and rate-limits each request.
- The Rate-limit store keeps the per-client request counters in Redis.

Inside the Gateway, each request goes through three components in a fixed order:

1. The Auth middleware validates the JWT of the caller.
2. The Router selects the target service from the path and the headers.
3. The Rate limiter checks the quota of the client and forwards the request over gRPC.

The edge team owns the API Gateway. A change to a public route starts with this team, also when a backend service adds the endpoint.
