# Redis cache

The Redis cache keeps copies of data that the API reads often, such as a user by ID. It decreases the response time for these lookups and the number of reads on PostgreSQL.

Only the business services in the API container connect to Redis. They use the Redis protocol. The HTTP handlers and the repositories do not use the cache.

A lookup uses these steps:

1. The business service reads the key, for example `user:{id}`, from Redis.
2. On a cache hit, the business service uses the value from Redis.
3. On a cache miss, it reads the data through the repositories. Then it writes a copy to Redis with a time to live (TTL) of 5 minutes.

When a user changes, the business service deletes the cache entry for that user.

The cache keeps no data that is not also in PostgreSQL. Thus you can clear the cache at any time without data loss. If Redis is not available, the business services read from the repositories and requests become slower.
