project "order-processing" {
  description   = "Serverless order processing on AWS Lambda, API Gateway, SNS, SQS and DynamoDB"
  ayida_version = "~> 2.0"
}

# Lambda functions live in functions.ayida.hcl and the production environment in
# deployment.ayida.hcl. ayida merges every *.ayida.hcl under the project root.

person "customer" {
  title       = "Customer"
  description = "Places and tracks orders"
  docs        = "./docs/customer.md"

  uses "orders" {
    target      = container.api_gateway
    description = "Creates and views orders"
    technology  = "HTTPS"
  }
}

person "admin" {
  title       = "Admin"
  description = "Lists and cancels orders"
  docs        = "./docs/admin.md"

  uses "manage" {
    target      = container.api_gateway
    description = "Manages orders"
    technology  = "HTTPS"
  }
}

system "order_processing" {
  title       = "Order Processing API"
  description = "Order creation, payment processing and fulfillment"
  owner       = "orders-team"
  docs        = "./docs/order-processing.md"
  tags        = ["serverless"]
}

# Managed AWS resources

container "api_gateway" {
  system      = system.order_processing
  title       = "API Gateway"
  description = "REST API for order operations; Cognito authorizer on every route"
  technology  = "API Gateway REST API"
  docs        = "./docs/api-gateway.md"
  tags        = ["aws"]

  uses "authorize" {
    target      = container.user_pool
    description = "Validates the bearer token"
    technology  = "JWT"
  }
}

container "user_pool" {
  system      = system.order_processing
  title       = "User pool"
  description = "Customer and admin sign-in"
  technology  = "Cognito User Pool"
  docs        = "./docs/user-pool.md"
  tags        = ["aws"]
}

# Create order publishes each new order once. The topic copies it to one queue
# per event processor, so every processor sees every order.

container "order_events" {
  system      = system.order_processing
  title       = "Order events topic"
  description = "One message per new order, copied to each processing queue"
  technology  = "Amazon SNS"
  shape       = "topic"
  docs        = "./docs/order-events.md"
  tags        = ["aws", "async"]

  uses "to_payment" {
    target      = container.payment_queue
    description = "Subscription, raw message delivery"
    technology  = "SNS to SQS"
    kind        = "async"
  }

  uses "to_inventory" {
    target      = container.inventory_queue
    description = "Subscription, raw message delivery"
    technology  = "SNS to SQS"
    kind        = "async"
  }

  uses "to_notification" {
    target      = container.notification_queue
    description = "Subscription, raw message delivery"
    technology  = "SNS to SQS"
    kind        = "async"
  }
}

container "payment_queue" {
  system      = system.order_processing
  title       = "Payment queue"
  description = "New orders for Process payment"
  technology  = "Amazon SQS"
  shape       = "queue"
  docs        = "./docs/payment-queue.md"
  tags        = ["aws", "async"]

  uses "dead_letter" {
    target      = container.order_dlq
    description = "After 3 failed receives"
    technology  = "Redrive policy"
    kind        = "async"
  }
}

container "inventory_queue" {
  system      = system.order_processing
  title       = "Inventory queue"
  description = "New orders for Update inventory"
  technology  = "Amazon SQS"
  shape       = "queue"
  docs        = "./docs/inventory-queue.md"
  tags        = ["aws", "async"]

  uses "dead_letter" {
    target      = container.order_dlq
    description = "After 3 failed receives"
    technology  = "Redrive policy"
    kind        = "async"
  }
}

container "notification_queue" {
  system      = system.order_processing
  title       = "Notification queue"
  description = "New orders for Send notification"
  technology  = "Amazon SQS"
  shape       = "queue"
  docs        = "./docs/notification-queue.md"
  tags        = ["aws", "async"]

  uses "dead_letter" {
    target      = container.order_dlq
    description = "After 3 failed receives"
    technology  = "Redrive policy"
    kind        = "async"
  }
}

container "order_dlq" {
  system      = system.order_processing
  title       = "Dead-letter queue"
  description = "Messages that failed processing"
  technology  = "Amazon SQS"
  shape       = "queue"
  docs        = "./docs/order-dlq.md"
  tags        = ["aws", "async"]
}

container "schedule" {
  system      = system.order_processing
  title       = "Schedules"
  description = "Daily report and expired-order cleanup"
  technology  = "EventBridge rules"
  docs        = "./docs/schedule.md"
  tags        = ["aws"]
}

container "orders_table" {
  system      = system.order_processing
  title       = "Orders table"
  description = "Orders and their status"
  technology  = "DynamoDB"
  shape       = "database"
  docs        = "./docs/orders-table.md"
  tags        = ["aws"]
}

container "secrets" {
  system      = system.order_processing
  title       = "Secrets"
  description = "Provider API keys"
  technology  = "AWS Secrets Manager"
  docs        = "./docs/secrets.md"
  tags        = ["aws"]
}

# External integrations

external "payment_provider" {
  title       = "Payment provider"
  description = "Card payment processing"
  docs        = "./docs/payment-provider.md"
}

external "email_provider" {
  title       = "Email provider"
  description = "Transactional email delivery"
  docs        = "./docs/email-provider.md"
}

external "inventory_service" {
  title       = "Inventory service"
  description = "Stock levels and reservations"
  docs        = "./docs/inventory-service.md"
}

view "order-intake" {
  include   = [person.customer, container.api_gateway, container.api_handlers, container.order_events]
  direction = "right"
}

view "async-processing" {
  tags      = ["async"]
  include   = [container.event_processors]
  direction = "right"
}
