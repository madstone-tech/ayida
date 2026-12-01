# E-Commerce Platform

The E-Commerce Platform is the online shop. It lets a Customer find products, fill a cart, and place and track orders. It is a classic three-tier web application:

| Tier | Containers | Technology |
|---|---|---|
| Presentation | Frontend | React 18, TypeScript |
| Application | Backend API | Go, Chi |
| Data | Primary DB, Read replica, Backup storage | PostgreSQL 15, object storage |

Each tier talks only to the tier below it. The Frontend runs in the browser and calls the Backend API over HTTPS/JSON. The Backend API holds all business logic and is the only part of the system that connects to the database. It sends writes to the Primary DB and reads to the Read replica.

The Primary DB streams its changes to the Read replica and writes a daily backup to Backup storage. Thus the read load does not slow down the writes, and a recent copy of the data is always available for a restore.
