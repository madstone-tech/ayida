# Shared platform

The shared platform is the infrastructure that every service depends on but no single service owns. The platform team owns and operates it.

Today the platform has one container, the Event bus. The services use it to send domain events to each other. Thus a service does not need to know which other services react to its changes.

## Rules for the services

- A service publishes an event only after it commits its own state.
- Each consumer is idempotent, so a redelivered event is safe.
- A service publishes only to topics with its own prefix.

## Operation

The platform team runs the Event bus as a managed Kafka cluster on the data node in AWS `eu-west-1`. The service teams do not operate brokers. They ask the platform team for new topics.
