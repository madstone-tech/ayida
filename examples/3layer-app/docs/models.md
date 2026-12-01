# Models

The Models are the Go types for the business data of the Backend API. The Repositories fill them from database rows. The Services and the HTTP handlers use them in the business logic and in the JSON responses.

There is one Model for each table of the Primary DB:

| Model | Fields |
|---|---|
| User | ID, email, password hash, creation time |
| Product | ID, name, description, price, stock |
| Order | ID, user ID, status, total, creation time |

IDs are UUIDs. Prices and totals use a decimal type, not a floating-point type, so that amounts do not change through rounding.

The Models contain no SQL and no business logic. The password hash never goes into a JSON response. The User Model excludes it from the JSON encoding.
