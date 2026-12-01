# SMS provider

The SMS provider is an external service that delivers text messages to the phone numbers of users. The Notifier uses it for short, urgent messages, for example a shipping notification.

The Notifier calls the provider over HTTPS as an asynchronous call. It sends the phone number from the notification preferences and a short text from the template.

Each message costs money, so the Notifier sends SMS only to users who selected this channel. The Notifier treats the provider as unreliable and retries failed sends. The API key of the provider is a secret of the Notifier deployment.
