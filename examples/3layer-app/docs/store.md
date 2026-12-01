# Redux store

The Redux store holds the client-side state of the Frontend. It is the only component of the Frontend that calls the Backend API. It uses Redux Toolkit.

The store has three state slices:

| Slice | Contents |
|---|---|
| Catalog | Product lists, product details and search results |
| Cart | Items and quantities that the Customer selected |
| Session | The access token, the refresh token and the signed-in user |

The UI components dispatch actions to the store and select state from it. For each action that needs data, the store sends an HTTPS/JSON request to the Backend API. The request goes to the `/api/v1` endpoints, and the Middleware of the Backend API receives it first.

The store adds the access token to each authenticated request. When the Backend API rejects an expired token, the store calls `POST /api/v1/auth/refresh` and sends the request again. For each call, the store records a loading state and an error state, which the UI components show.
