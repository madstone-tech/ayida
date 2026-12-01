# User Service

The User Service handles all user operations: registration, login, profile management, password reset and session management. The identity team owns it.

## Structure

| Container | Technology | Content |
|---|---|---|
| User API | Go, gRPC | The logic for users, credentials and tokens |
| User DB | PostgreSQL | User accounts and profiles |
| Session cache | Redis | Active sessions |

## Relations

The apps reach the service through the Gateway on `/api/users/*`. The Order API calls the User API to look up the ordering user.

The User API issues the JWTs that the customer apps and the partners send with each request. The Auth middleware in the Gateway validates these tokens without a call to the User Service. Thus the User Service does not carry the load of the token checks.

The service publishes `user.created`, `user.updated` and `user.deleted` to the Event bus. The Notification Service and the Order Service react to these events.
