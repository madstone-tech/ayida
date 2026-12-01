# Generate daily report

Generate daily report gives the orders team a summary of each day. The `DailyReportSchedule` rule runs it every day at 01:00 UTC.

The function queries the `by-day` index of the Orders table for the previous UTC day. It reads all pages of the result and calculates these values:

- Number of orders created
- Number of orders for each `status`
- Total amount of paid orders, for each currency
- Number of orders with `inventory_status` `out_of_stock`

The function publishes the values as CloudWatch custom metrics. It also writes the full summary as one structured log entry. The orders team dashboard shows the metrics.

The function only reads data. If a run fails, the next attempt gives the same result. To make the report for a different day, invoke the function manually with a `date` field (`YYYY-MM-DD`) in the event. The function name is `order-processing-generate-daily-report`.
