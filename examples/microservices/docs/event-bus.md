# Event bus

The Event bus is the Apache Kafka cluster that carries domain events between the services. In production, it runs on Amazon MSK on the data node.

## Topics

| Topic prefix | Producer | Consumers |
|---|---|---|
| `user.*` | User Service | Order Service, Notification Service |
| `order.*` | Order Service | Notification Service |

## Events

| Event | Producer | Consumer |
|---|---|---|
| `user.created` | User API | Notifier |
| `user.updated` | User API | None today |
| `user.deleted` | User API | Order API |
| `order.created`, `order.paid`, `order.shipped`, `order.delivered` | Order API | Notifier |

## Delivery

Producers publish after they commit their own state. The producers use the user ID or the order ID as the message key. Thus Kafka keeps the events of one user or one order in sequence.

Kafka delivers each event at least once. Consumers are idempotent, so redelivery is safe. When a consumer stops, the events wait in the topic until the consumer is available again.
