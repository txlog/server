# How to Detect Transaction Anomalies

Txlog Server finds unusual patterns in the transactions. Examples are an update of many packages, or many changes to the
same package. Use these patterns to find operational problems or security problems early.

## Find Anomalies in the Dashboard

1. Open **Analytics** > **Anomaly Detection**.
2. Under **Time Period**, select a period from 7 to 90 days.
3. Optional: select a severity. The page then shows only the anomalies with that severity.

For each anomaly, the page shows:

- the host
- the type (High Volume, Rapid Change or Downgrade)
- a description (for example, the number of changed packages)
- the time and the severity.

## Get Anomalies from the API

Use the `/v1/reports/anomalies` endpoint.

To get all anomalies of a number of days:

```bash
curl "http://localhost:8080/v1/reports/anomalies?days=7" -H "X-API-Key: YOUR_API_KEY"
```

To get only the anomalies with high severity:

```bash
curl "http://localhost:8080/v1/reports/anomalies?days=30&severity=high" -H "X-API-Key: YOUR_API_KEY"
```

## Anomaly Types

| Type           | Condition                                                  | Severity                         | Possible cause                                       |
| :------------- | :--------------------------------------------------------- | :------------------------------- | :--------------------------------------------------- |
| `high_volume`  | One transaction changed more than 50 packages.             | Medium. More than 100: high.     | A bulk operation.                                    |
| `rapid_change` | A package changed more than 3 times in 24 hours on a host. | Medium. More than 5 times: high. | A configuration problem or a failed upgrade.         |
| `downgrade`    | A package changed to an older version.                     | Low.                             | A rollback, or an attempt to avoid a security patch. |
