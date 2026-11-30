deployment "prod" {
  provider = "aws"
  region   = "eu-west-1"

  instance "api" {
    of = container.payments_api

    binding "terraform" {
      address = "module.api.*"
    }
  }
}
