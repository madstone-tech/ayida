# Rate-limit store

The Rate-limit store is a Redis instance that holds the request counters of each client. The Rate limiter component of the Gateway reads and increments these counters for every request. No other element uses the store.

## Data

| Key | Value | Expiry |
|---|---|---|
| `rl:<client-id>:<minute>` | Number of requests of the client in this one-minute window | End of the window |

The Rate limiter increments the key in one atomic Redis operation. Thus the three Gateway replicas can share one counter without a race.

## Failure

The data is temporary. Each key expires at the end of its window, so the store needs no backup. If Redis restarts, each client starts a new window with its full quota.

If the Gateway cannot connect to the store, the Rate limiter lets the request continue and logs a warning. The API stays available, but the limits do not apply until the store is available again.
