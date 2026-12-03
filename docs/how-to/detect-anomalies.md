# How to Detect Transaction Anomalies

Txlog Server analyzes transaction data to identify unusual patterns, such as bulk package updates or rapid, repeated
changes to identical packages. This functionality allows you to detect operational issues or security concerns early.

## Identifying Anomalies via the UI

1. Open the Txlog Server dashboard and navigate to **Analytics** > **Anomaly Detection**.
2. Under **Time Period**, select the period you wish to analyze, from 7 to 90 days.
3. Optionally, choose a severity. Only anomalies of exactly that severity are listed.
4. Each anomaly shows the host, its type (High Volume, Rapid Change or Downgrade), a description such as the number of
   packages changed, when it was detected, and its severity.

## Retrieving Anomalies via the API

You can programmatically fetch anomalies using the `/v1/reports/anomalies` endpoint.

### Basic Query

To check for all anomalies within a specific number of days:

```bash
curl "http://localhost:8080/v1/reports/anomalies?days=7" -H "X-API-Key: YOUR_API_KEY"
```

### Filtering by Severity

You can narrow your analysis to focus exclusively on highly severe events:

```bash
curl "http://localhost:8080/v1/reports/anomalies?days=30&severity=high" -H "X-API-Key: YOUR_API_KEY"
```

## Understanding Anomaly Types

- **`high_volume`**: A single transaction changed more than 50 packages (medium severity) or more than 100 (high). Use
  this to track bulk operations.
- **`rapid_change`**: The same package changed on a host more than 3 times in 24 hours (medium severity) or more than 5
  (high). This may indicate configuration flapping or failing upgrades.
- **`downgrade`**: A package went back to an older version (low severity). Downgrades may signify an attempt to
  circumvent security patches or a quick rollback of a failing application deployment.
