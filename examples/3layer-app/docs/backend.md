# Backend API

The Backend API is the application tier of the E-Commerce Platform. It is a REST service written in Go with the Chi router. It is the only part of the system that holds business logic and connects to the database.

The Backend API has these responsibilities:

- User authentication and authorization with JWT
- Product catalog management
- Order processing
- Payment integration

The code has three layers:

| Layer | Components |
|---|---|
| API | Middleware, HTTP handlers |
| Business | Services, Validators |
| Data | Repositories, Models |

A request from the Redux store of the Frontend goes through the Middleware, then to the HTTP handlers, the Services and the Repositories. The Repositories use the pgx PostgreSQL driver. They send writes to the Primary DB and reads to the Read replica.

The service keeps no session state in memory, because each request carries its own JWT. Thus more instances can run in parallel under load. If the Primary DB is not available, write requests fail, but catalog reads from the Read replica can continue.
