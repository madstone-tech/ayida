# Gateway

The Gateway is the Kong Gateway deployment that receives all external traffic. Lua plugins add the custom logic that Kong does not supply. The customer apps and the third-party integrators call it over HTTPS.

## Request pipeline

Each request goes through three components:

1. The Auth middleware validates the JWT.
2. The Router selects the backend service.
3. The Rate limiter checks the quota and calls the User API, the Order API or the Notifier over gRPC.

The Gateway also logs each request and response. It transforms the public HTTP request into the gRPC call of the target service, and it transforms the reply back to JSON.

## Operation

Production runs three replicas on the edge node of the cluster in AWS `eu-west-1`. The replicas keep no state of their own. They share the rate-limit counters through the Rate-limit store. Thus a client gets the same quota on each replica. You can add replicas without a change to the configuration.
