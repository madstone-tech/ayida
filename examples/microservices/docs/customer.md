# Customer

A customer is a person who uses the web app or the mobile app to manage an account and place orders.

The apps send every request over HTTPS to the Gateway. They never call a backend service directly. The customer signs in through the User API and gets a JWT. The apps send this token with each request, and the Auth middleware validates it.

All customer traffic shares the customer limits of the Rate limiter. When a customer sends too many requests, the apps get HTTP 429 and must wait before they try again.

The customer also receives order and account messages from the Notifier by email, SMS or push notification. The notification preferences of the customer select the channels.
