# Order DB

The Order DB is the PostgreSQL database of the Order Service. Only the Order API reads and writes it, over SQL. In production, it runs on Amazon RDS on the data node.

## Tables

| Table | Content |
|---|---|
| `orders` | One row for each order: ID, user ID, current status, total and creation time |
| `order_items` | The products, quantities and prices of each order |
| `order_status_history` | One row for each status change, with the time of the change |

The history table only receives new rows. The Order API never changes or deletes a history row. Thus the table gives a full record of each order.

## Anonymization

When the Order API consumes `user.deleted`, it replaces the user ID and the delivery address in the orders of that user. The order totals and the status history stay, so reports stay correct.

## Backup

The data is the record of all sales. It needs regular backups and point-in-time recovery, which the RDS instance supplies.
