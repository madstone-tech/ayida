# Scheduled tasks

The Scheduled tasks are two Lambda functions that maintain the Orders table in the background. EventBridge rules in the Schedules invoke them. No request or message invokes them.

| Function | Schedule | Work |
|----------|----------|------|
| Generate daily report | Daily, 01:00 UTC | Summarizes the orders of the previous day |
| Clean up expired orders | Hourly | Cancels orders left unpaid past their expiry |

Both functions read the Orders table directly with `Query`. They do not use the Order events topic, the queues or an external service. Both functions run Go on `provided.al2` (arm64).

Both functions are safe to run again. A second run of the report gives the same totals. A second run of the cleanup finds no orders that the first run canceled. The function names are `order-processing-generate-daily-report` and `order-processing-cleanup-expired-orders`. The CloudFormation logical IDs are `DailyReportFunction` and `CleanupExpiredFunction`.
