# Email provider

The email provider is an external service that delivers the transactional and marketing email of the system. Transactional email includes the welcome email, order confirmations and delivery confirmations.

The Notifier calls the provider over HTTPS. The call is asynchronous: the Notifier does not wait for delivery to the mailbox. The Notifier renders the message from a template first, so the provider only delivers it.

The Notifier treats the provider as unreliable. It retries a failed send with an increasing delay between attempts. After the last attempt, it records the message as failed. The API key of the provider is a secret of the Notifier deployment.
