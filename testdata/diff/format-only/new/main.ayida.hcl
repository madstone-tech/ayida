# Systems first now, and a new comment.
system "ledger" { description = "Books payments" }

system "payments" {

  description = "Takes payments"

}

project "shop" { description = "Online shop" }

/* Customers buy things. */
person "customer" {
  uses "web" { target = container.web }
  description = "Buys things"
}
