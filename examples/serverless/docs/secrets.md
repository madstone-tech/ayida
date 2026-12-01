# Secrets

Secrets Manager holds the API keys of the external providers. No key is in the code, in an environment variable or in the template.

| Secret | Logical ID | Read by |
|--------|------------|---------|
| `payment-provider-key` | `PaymentProviderSecret` | Process payment |
| `email-provider-key` | `EmailProviderSecret` | Send notification |

A function gets the secret name from an environment variable: `PAYMENT_SECRET_NAME` or `EMAIL_SECRET_NAME`. It reads the value with `secretsmanager:GetSecretValue` at cold start. Then it keeps the value in memory for the life of the execution environment. Each function role can read only the secret of its own provider.

Because of this cache, a running function uses the old key for some time after a rotation. During a rotation, the provider must accept the old key and the new key. The Inventory service does not use a key from Secrets Manager.
