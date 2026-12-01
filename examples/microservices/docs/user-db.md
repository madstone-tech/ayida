# User DB

The User DB is the PostgreSQL database of the User Service. Only the User API reads and writes it, over SQL. In production, it runs on Amazon RDS on the data node.

## Tables

| Table | Content |
|---|---|
| `users` | One row for each account: ID, email address, password hash, status and creation time |
| `profiles` | The name, the delivery address and the language of each user |

The `users` table never stores a password. It stores only a salted hash.

## Deletion

When a user deletes the account, the User API deletes the rows of that user. Then it publishes `user.deleted`, so the Order API can anonymize the orders of the user.

## Backup

The User DB is the only source of user accounts. It needs regular backups and point-in-time recovery, which the RDS instance supplies.
