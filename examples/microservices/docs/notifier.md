# Notifier

The Notifier is a Node.js service that sends notifications and manages the notification preferences of users. It has two inputs: Kafka events and gRPC calls.

## Events consumed

| Event | Message |
|---|---|
| `order.created` | Order confirmation |
| `order.shipped` | Shipping notification |
| `order.delivered` | Delivery confirmation |
| `user.created` | Welcome email |

The Notifier subscribes to all `order.*` events. It takes no action on `order.paid`.

## gRPC methods

- `SendNotification(NotificationRequest)` - Send an immediate notification. The Order API calls this method.
- `GetPreferences(PreferencesRequest)` - Get the notification preferences of a user.
- `UpdatePreferences(UpdatePreferencesRequest)` - Update the preferences.

The Rate limiter forwards `/api/notifications/*` requests to the preference methods.

## How it works

For each message, the Notifier reads the preferences and the template from the Notification DB. It renders one message for each selected channel. Then it sends each message through the provider SDK over HTTPS.

## Operation

Production runs two replicas in one Kafka consumer group. Kafka gives each event to one replica. The event handling is idempotent, so a redelivered event does not send a second message.
