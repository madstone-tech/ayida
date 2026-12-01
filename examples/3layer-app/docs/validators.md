# Validators

The Validators check input and business rules in the Backend API. The Services call them before they change data. The Validators do not change data and do not access the database. They only return a list of errors, or no error.

The Validators do two types of checks:

- Input checks: required fields are present, an email address has a valid format, a price is more than zero, and an ID is a valid UUID.
- Business rule checks: an order has at least one item, each quantity is a positive number, and only an admin can create a product.

Each error has a field name and a message. The Services return the errors, and the HTTP handlers send them to the Frontend with the status code `400`. The UI components can then show each message next to its field.

The rules are in one place. Thus each endpoint applies the same rules in the same way.
