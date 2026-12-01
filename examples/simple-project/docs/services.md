# Business services

The business services contain the business logic of the API container. They are plain Go code without HTTP and without SQL. The HTTP handlers call them with input that is already validated.

A business service applies the rules for user records. For example, each user must have a unique email address, and an update must not change the user ID. If a rule fails, the business service returns a typed error. The HTTP handlers change this error into an HTTP status code.

The business services use two paths for data:

- **Lookups**: A business service reads frequent lookups, such as a user by ID, through the Redis cache. On a cache miss, it reads the data from the repositories and writes a copy to the cache.
- **Changes**: Create, update and delete operations go to the repositories. After a change, the business service deletes the old cache entry. Thus the next read gets current data.

If Redis does not respond, the business service continues as for a cache miss and reads from the repositories. A cache failure makes requests slower, but the requests do not fail.
