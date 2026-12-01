# Repositories

The repositories are the data access layer of the API container. They are the only code that connects to PostgreSQL. The business services call them and get Go structs, not database rows.

Each repository is for one table. The users repository has one Go method for each operation: list, get by ID, create, update and delete. Each method sends one parameterized SQL statement. The repositories never make SQL from strings, so user input cannot change a statement.

The repositories change database errors into errors that the business services know:

- "No rows" becomes a "not found" error.
- A unique key violation becomes a "duplicate" error.

An operation that changes more than one row uses one database transaction. If a step fails, the repository does a rollback of the full transaction.

All repositories share one pool of PostgreSQL connections. The pool limits the number of open connections, so a peak of requests cannot use all connections of the database.
