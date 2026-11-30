container "web" {
  system     = system.payments
  technology = "React"

  uses "api" {
    target = container.api
  }
}

container "api" {
  system     = system.payments
  technology = "Lambda (Node)"

  uses "orders" {
    target = container.orders_db
  }
}

container "orders_db" {
  system     = system.payments
  technology = "PostgreSQL"
}

container "orders_aurora" {
  system     = system.payments
  technology = "Aurora"
}

container "batch_worker" {
  system     = system.payments
  technology = "Go"
}
