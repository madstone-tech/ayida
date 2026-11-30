container "worker" {
  technology = "Go"
  system = system.payments
}

container "orders_aurora" {
  technology = "Aurora"
  system = system.payments
}

container "api" {
  uses "orders" {
    target = container.orders_db
  }
  technology = "Lambda (Node)" # the runtime
  system = system.payments
}

container "orders_db" {
  system = system.payments
  technology = "PostgreSQL"
}

container "web" {
  uses "api" { target = container.api }

  technology = "React"
  system = system.payments
}
