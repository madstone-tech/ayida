# API

The API container is the only part of the API Service that runs application code. It is a Go program that uses the `net/http` package of the standard library. It does not use a web framework.

The code follows a clean architecture pattern. It has three layers, and each layer calls only the layer below it:

1. **HTTP handlers** receive the requests, validate the input and write the JSON responses.
2. **Business services** apply the business logic. They read frequent lookups through the Redis cache.
3. **Repositories** read and write PostgreSQL data with SQL.

These layers keep HTTP details out of the business logic and keep SQL out of the business services. You can test each layer with a fake version of the layer below it.

The API keeps no state between requests. All data is in PostgreSQL and in the Redis cache. Thus you can run more than one copy of the API at the same time to increase capacity.

## Run the service

```bash
# Run the service
go run cmd/api/main.go

# Run the tests
go test ./...
```
