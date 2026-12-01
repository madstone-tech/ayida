# API Service

The API Service is the main entry point for client applications. It gives one RESTful interface to all application functions. In this example, these functions manage user records.

The system has three containers:

| Container | Technology | Function |
|-----------|------------|----------|
| API | Go, `net/http` | Receives the HTTPS requests and applies the business rules |
| PostgreSQL | PostgreSQL 15 | Keeps all persistent data |
| Redis cache | Redis 7 | Keeps copies of frequent lookups |

The Client is the only user of the system. It sends HTTPS requests with JSON bodies to the HTTP handlers in the API container. The system does not call other systems.

A request always moves in one direction. The HTTP handlers call the business services. The business services call the repositories and the Redis cache. Only the repositories connect to PostgreSQL.

PostgreSQL is the source of truth. The Redis cache only makes frequent reads faster. If Redis is not available, the API Service continues to operate, but each lookup goes to PostgreSQL and responses are slower.
