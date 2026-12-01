# Notification Service

The Notification Service sends all outbound messages to users. It exists so that the other services do not connect to email, SMS or push providers themselves. The engagement team owns it.

## Channels

| Channel | External provider | Use |
|---|---|---|
| Email | Email provider | Transactional and marketing email |
| SMS | SMS provider | Text messages |
| Push | Push provider | Mobile push notifications |

## Structure

The service has two containers. The Notifier sends the messages and manages the preferences of each user. The Notification DB stores the message templates and the preferences in MongoDB.

## Inputs

The service gets work in three ways:

- Domain events from the Event bus, for example a new order or a new user.
- Direct gRPC calls from the Order API for immediate notifications.
- Preference requests from the apps, which the Gateway routes to `/api/notifications/*`.

A message never blocks the operation that caused it. When a provider fails, the order or the registration is already complete.
