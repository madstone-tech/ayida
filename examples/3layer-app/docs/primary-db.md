# Primary DB

The Primary DB is the PostgreSQL 15 database that stores all persistent data of the E-Commerce Platform. It is the only database that accepts writes. Only the Repositories of the Backend API connect to it.

The schema has three tables:

| Table | Columns |
|---|---|
| `users` | `id` (UUID, PK), `email` (VARCHAR, UNIQUE), `password_hash` (VARCHAR), `created_at` (TIMESTAMP) |
| `products` | `id` (UUID, PK), `name` (VARCHAR), `description` (TEXT), `price` (DECIMAL), `stock` (INTEGER) |
| `orders` | `id` (UUID, PK), `user_id` (UUID, FK), `status` (VARCHAR), `total` (DECIMAL), `created_at` (TIMESTAMP) |

The constraints keep the data correct: each email is unique, and each order refers to a user that exists.

The Primary DB streams its changes to the Read replica with asynchronous streaming replication. It also writes a daily backup to Backup storage. If the Primary DB fails, the Backend API cannot accept new orders until the operators restore the service.
