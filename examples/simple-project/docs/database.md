# PostgreSQL

PostgreSQL 15 is the primary relational store of the API Service. It keeps all persistent data. It is the source of truth: if the Redis cache and PostgreSQL do not agree, the data in PostgreSQL is correct.

Only the repositories in the API container connect to the database. They use SQL. No other component and no external system has access. This rule keeps the schema private, so the team can change the schema without an effect on the Client.

## Tables

| Table | Columns | Notes |
|-------|---------|-------|
| `users` | `id`, `name`, `email`, `created_at`, `updated_at` | One row for each user of the `/api/v1/users` endpoints. `email` is unique. |

The Redis cache decreases the read load on the database, because the business services read frequent lookups from Redis first. Writes always go to PostgreSQL.

The Redis cache is not a backup. It keeps only copies of some data for a short time. Thus the database must have its own backups.
