# Session cache

The Session cache is a Redis store that holds the active sessions of users. Only the User API uses it. In production, it runs as an Amazon ElastiCache replication group on the data node.

## Data

| Key | Value | Expiry |
|---|---|---|
| `session:<session-id>` | User ID, hash of the refresh token, device and creation time | Lifetime of the refresh token |

The User API writes a session after a successful login. `RefreshToken` reads the session before it issues a new JWT. A logout deletes the key.

## Failure

The sessions are not stored anywhere else. If the cache loses its data, all users must sign in again. Access tokens that the apps already have stay valid until they expire, because the Auth middleware validates them without the cache.
