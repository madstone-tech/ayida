container "web" {
  system     = system.payments
  technology = "React"

  uses "api" {
    target = container.payments_api
  }
}

container "payments_api" {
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

container "worker" {
  system     = system.payments
  technology = "Go"
}
