project "shop" {
  description = "Online shop"
}

# The people who use the shop.
person "customer" {
  description = "Buys things"

  uses "web" {
    target = container.web
  }
}

system "payments" {
  description = "Takes payments"
}

system "ledger" {
  description = "Books payments"
}

moved {
  from = container.api
  to   = container.payments_api
}
