# User API

The User API is a Go service that handles registration, login, profiles and tokens. The Rate limiter forwards `/api/users/*` requests to it. The Order API also calls it over gRPC to look up the ordering user.

## gRPC methods

- `CreateUser(CreateUserRequest)` - Register a new user.
- `GetUser(GetUserRequest)` - Get a user by ID.
- `UpdateUser(UpdateUserRequest)` - Update a user profile.
- `AuthenticateUser(AuthRequest)` - Validate credentials.
- `RefreshToken(RefreshRequest)` - Refresh a JWT.

The User API also handles password reset.

## Events published

- `user.created` - New user registered.
- `user.updated` - User profile updated.
- `user.deleted` - User account deleted.

## How it works

The User API stores accounts and profiles in the User DB over SQL. After a successful `AuthenticateUser`, it creates a session in the Session cache and returns a JWT. `RefreshToken` checks the session in the cache before it issues a new token.

The User API publishes each event only after the database transaction commits. Production runs two replicas on the services node.
