# Push provider

The push provider is an external service that delivers notifications to the mobile app on the devices of users. It sends each message on to the push services of the mobile platforms.

The Notifier calls the provider over HTTPS as an asynchronous call. It sends the device tokens from the notification preferences and the rendered message.

A device token becomes invalid when the user removes the app. The provider then reports the token as invalid, and the Notifier removes it from the preferences. The Notifier treats the provider as unreliable and retries other failed sends. The API key of the provider is a secret of the Notifier deployment.
