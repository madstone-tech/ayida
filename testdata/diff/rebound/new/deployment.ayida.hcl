deployment "prod" {
  provider = "aws"
  region   = "eu-west-1"

  instance "api" {
    of = container.api

    binding "terraform" {
      address = "module.payments.*"
    }
  }
}
