# Schedules

The Schedules are EventBridge rules that start the Scheduled tasks at fixed times. No request or message starts these functions.

| Rule | Expression | Target |
|------|------------|--------|
| `DailyReportSchedule` | `cron(0 1 * * ? *)`, daily at 01:00 UTC | Generate daily report |
| `CleanupSchedule` | `rate(1 hour)` | Clean up expired orders |

EventBridge invokes each target function asynchronously. If an invocation fails, Lambda tries it two more times. Both functions are safe to run again, so a retry does not change the result.

To stop a task for a period, disable its rule. The function stays deployed, and you can invoke it manually. The rule names are also the CloudFormation logical IDs.
