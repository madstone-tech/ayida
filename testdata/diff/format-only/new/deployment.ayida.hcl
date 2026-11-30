deployment "prod" {
  region = "eu-west-1"
  provider = "aws"
  instance "api" {
    binding "terraform" { address = "module.api.*" }
    of = container.api
  }
}
