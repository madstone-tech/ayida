# Inventory service

The Inventory service is an external system that owns the stock levels of all products. The Order Processing API does not keep stock data. It asks this service to reserve stock for each order.

Update inventory calls the service over HTTPS with the order ID and the list of items. The service holds the stock for the order. It uses the order ID to find repeated requests, so a retry does not reserve stock two times. When the stock is not sufficient, the service returns 409 Conflict.

The service does not use an API key from Secrets Manager. It accepts requests that are signed with AWS Signature Version 4 by the IAM role of Update inventory.
