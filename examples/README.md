# ayida examples

Four small architectures written in the ayida language. Each directory is a complete project: one
or more `*.ayida.hcl` files plus a `docs/` folder of markdown prose referenced with
`docs = "./docs/…"`. All four pass `ayida validate --strict` with no errors and no warnings.

The language is described in [docs/language.md](../docs/language.md).

| Example | Shows |
|---|---|
| [simple-project](./simple-project/) | The minimum: one system, a client, three containers, three components, one declared view |
| [3layer-app](./3layer-app/) | A three-tier web app as one system; components per tier, a read replica and backups, the `elk` layout, a tag-based view |
| [microservices](./microservices/) | Four services as separate systems, one file per service, Kafka events (`kind = "async"` and `"trigger"`), owners, a `prod` deployment with Terraform bindings |
| [serverless](./serverless/) | AWS Lambda, API Gateway, SNS fan-out to SQS, DynamoDB and EventBridge; Lambda triggers, `shape` on topics, queues, functions and tables, a `prod` deployment with CloudFormation bindings, laid out with `direction = "down"` |

## Running an example

Install ayida (`brew install --cask madstone-tech/tap/ayida` or
`go install github.com/madstone-tech/ayida/v2@latest`), then from the repository root:

```bash
# Check the model. --strict makes warnings fail the run too.
ayida validate --strict -p examples/serverless

# Check the files are in canonical form (ayida fmt rewrites them).
ayida fmt --check -p examples/serverless

# Render diagrams (d2, svg), markdown and an HTML site into examples/serverless/dist.
ayida build -p examples/serverless

# Serve the site on http://127.0.0.1:8080 and rebuild on every change.
ayida serve -p examples/serverless

# Ask questions of the model, or export it.
ayida query -p examples/serverless --help
ayida export -p examples/serverless --format json
```

Without `-p`, ayida uses the current directory, so `cd examples/serverless && ayida build` works
too. Rendering is in-process; no `d2` binary is needed.

`dist/` is generated output and is not committed here.

## Starting your own

Copy `simple-project`, rename the `project` block, and replace the elements. Run
`ayida validate` after each change: every error names a file, line and column.

## CI

[ci/](./ci/) has a GitHub Actions workflow and a Docker Compose file for validating and building
a ayida project.
