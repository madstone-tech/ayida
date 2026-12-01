# Repositories

The Repositories are the data-access layer of the Backend API. They contain all SQL statements of the service. They use pgx, the PostgreSQL driver for Go.

There is one repository for each table: users, products and orders. Each repository maps rows to the Models and Models to rows. The Services call the Repositories and never see SQL.

The Repositories use two connection pools:

| Pool | Target | Use |
|---|---|---|
| Write pool | Primary DB | Inserts, updates, transactions |
| Read pool | Read replica | Catalog lists, product details, order history |

Replication to the Read replica is asynchronous. Thus a row that was just written can be missing on the replica for a short time. Some reads must show the result of a write at once, for example the status of a new order. For these reads, the repository uses the Primary DB.

If the Read replica is not available, the read pool can use the Primary DB. If the Primary DB is not available, all writes fail.
