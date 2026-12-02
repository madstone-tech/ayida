# API handlers

The API handlers are the four Lambda functions behind the routes of the API Gateway. Each request waits for its function, so these functions do only fast work. They read or write the Orders table. Create order also publishes a message to the Order events topic.

| Function | Route |
|----------|-------|
| Create order | `POST /orders` |
| Get order | `GET /orders/{id}` |
| List orders | `GET /orders` |
| Cancel order | `DELETE /orders/{id}` |

Each function runs Go on `provided.al2` (arm64) with 256 MB of memory and a timeout of 30 seconds. Lambda scales the functions on demand.

| Variable | Description | Source |
|----------|-------------|--------|
| `ORDERS_TABLE` | DynamoDB table name | CloudFormation |
| `ORDER_EVENTS_TOPIC_ARN` | ARN of the Order events topic | CloudFormation |
| `LOG_LEVEL` | `DEBUG`, `INFO` or `WARN` | Static |
| `STAGE` | `dev`, `staging` or `prod` | CloudFormation |

Together, the functions need `dynamodb:GetItem`, `PutItem`, `Query` and `UpdateItem` on the `orders` table and its indexes. They also need `sns:Publish` on the `order-processing-order-events` topic. Each function role grants only the actions of that function.

All handlers use the same error rules. Input that is not valid returns 400 Bad Request. A failed DynamoDB conditional write returns 409 Conflict. Each log entry has a correlation ID.
