# Notification DB

The Notification DB is a MongoDB database that stores the message templates and the notification preferences of users. Only the Notifier reads and writes it.

## Collections

| Collection | Content |
|---|---|
| `templates` | One template for each message type, channel and language |
| `preferences` | The selected channels of each user, the email address, the phone number and the device tokens |

MongoDB fits this data because templates and preferences are documents with a variable structure. For example, a user can have zero or many device tokens.

## Failure

When the database is not available, the Notifier cannot render messages. It stops the consumption of events until the database is available again. The events stay in Kafka during this time, so no message is lost. Calls to `SendNotification` and to the preference methods fail with an error.
