# Read replica

The Read replica is a PostgreSQL 15 database that holds a copy of the Primary DB. It exists to take the read load off the Primary DB. Most of the traffic of an online shop is catalog reads.

The Primary DB streams its changes to the Read replica with asynchronous streaming replication. The Read replica accepts only reads. The Repositories of the Backend API send catalog lists, product details and order history to it.

Because replication is asynchronous, the Read replica can be a short time behind the Primary DB. Operators monitor this replication lag. Reads that must show a new write at once go to the Primary DB.

If the Read replica fails, the Backend API can send reads to the Primary DB. If the Primary DB fails, operators can promote the Read replica to be the new primary.
