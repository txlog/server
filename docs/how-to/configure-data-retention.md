# How to Configure Data Retention

Txlog Server deletes old executions on a schedule. This keeps the database small and fast.

## Configuration Variables

Two environment variables control the retention.

### 1. `CRON_RETENTION_DAYS`

The number of days that the server keeps the executions (the runs of the agent).

- **Default**: `7`
- **Example**: To keep the executions for a month, set it to `30`.
- The value must be a whole number. If it is not, the server keeps all executions.

Transactions do not expire. The job deletes only the transactions of a machine that has no active asset and that became
inactive more than 90 days ago.

### 2. `CRON_RETENTION_EXPRESSION`

The time when the cleanup job runs, in cron syntax.

- **Default**: `0 2 * * *` (each day at 2:00 AM)
- **Format**: `Minute Hour Day Month DayOfWeek`

## Steps to Configure

1. Open your `.env` file (or the configuration of your deployment).
2. Add or update the variables:

   ```bash
   # Keep data for 30 days
   CRON_RETENTION_DAYS=30

   # Run cleanup every Sunday at 3:00 AM
   CRON_RETENTION_EXPRESSION=0 3 * * 0
   ```

3. Restart the server.

## Make Sure That the Job Runs

After the scheduled time, find the "Housekeeping" lines in the server log:

```text
time=2026-12-06T03:00:00.000Z level=INFO msg="Housekeeping: executing task..."
time=2026-12-06T03:00:00.120Z level=INFO msg="Housekeeping: executions older than 30 days are deleted."
```
