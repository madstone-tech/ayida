# Order Processing API

The Order Processing API accepts orders from customers, charges them, reserves stock and sends confirmation emails. The orders team owns the system. It uses only managed AWS services, so the team operates no servers.

## How it works

Three types of event start the Lambda functions:

| Event source | Functions |
|--------------|-----------|
| API Gateway request | Create order, Get order, List orders, Cancel order |
| Message on the own queue of each function, copied from the Order events topic | Process payment, Update inventory, Send notification |
| EventBridge rule in the Schedules | Generate daily report, Clean up expired orders |

Create order writes the order to the Orders table and publishes one message to the Order events topic. The topic copies the message to one queue for each event processor. The event processors then do the slow work asynchronously, so the API replies quickly. Each function records its result on the order in the Orders table.

The system calls three external services over HTTPS: the Payment provider, the Inventory service and the Email provider.

## Technology

All functions use Go on the `provided.al2` runtime (arm64). DynamoDB stores the data. One AWS SAM template defines all resources.

## Security

- Each function has its own IAM role with least-privilege permissions.
- A Cognito authorizer on the API Gateway checks every request.
- DynamoDB encrypts data at rest. All traffic uses TLS.

## Observability

All functions write structured JSON logs to CloudWatch Logs. X-Ray traces every function. CloudWatch alarms monitor error rates, latency and the depth of the Dead-letter queue. Custom metrics give business values, for example orders created and payments processed.
