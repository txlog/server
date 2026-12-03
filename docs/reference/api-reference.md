# API Reference

This document provides a high-level reference for the Txlog Server API. For interactive documentation and testing, use
the Swagger UI at `/swagger/index.html`.

## Base URL

`/v1`

## Authentication

- **Header**: `X-API-Key: <key>` or `Authorization: Bearer <key>`
- **Required**: Only if OIDC or LDAP is enabled on the server. A browser signed in to the dashboard needs no key.

## Endpoints

Parameters in **bold** are required.

### Assets (Machines)

| Method | Path                        | Description                     | Query Params                                                  |
| :----- | :-------------------------- | :------------------------------ | :------------------------------------------------------------ |
| `GET`  | `/machines`                 | List active machines.           | `os`, `agent_version` (empty: assets that never reported one) |
| `GET`  | `/machines/ids`             | Get machine IDs for a hostname. | **`hostname`**                                                |
| `GET`  | `/assets/requiring-restart` | List assets flagged for restart. | -                                                            |

### Executions

| Method | Path          | Description                  | Query Params                                                  |
| :----- | :------------ | :--------------------------- | :------------------------------------------------------------ |
| `GET`  | `/executions` | List a machine's executions. | **`machine_id`**, `success` (true/false), `limit`, `offset`   |
| `POST` | `/executions` | Report a new execution.      | - (body: JSON execution object)                               |

### Transactions

| Method | Path                | Description                                              | Query Params                              |
| :----- | :------------------ | :------------------------------------------------------- | :---------------------------------------- |
| `GET`  | `/transactions`     | List a machine's transactions.                           | **`machine_id`**, `limit`, `offset`       |
| `GET`  | `/transactions/ids` | Get the IDs of a host's completed transactions.          | **`machine_id`**, **`hostname`**          |
| `POST` | `/transactions`     | Upload a transaction.                                    | `replace` (body: JSON transaction object) |
| `GET`  | `/items`            | Get a transaction with its package changes.              | **`machine_id`**, `transaction_id`        |
| `GET`  | `/items/ids`        | Get the IDs of a transaction's package changes.          | **`machine_id`**, `transaction_id`        |

`limit` is 100 by default and 500 at most. Without `transaction_id`, the `/items` endpoints use the machine's latest
transaction.

`POST /transactions` accepts an optional `replace` query parameter. Without it, a
transaction the server already holds for that `machine_id` is left untouched and
the response is `Transaction already exists`. With `replace=true` the stored
transaction is updated and its item list is deleted and rewritten from the
payload, in a single database transaction. The agent sends `replace=true` when
run as `txlog build --force`, which repairs a host recorded by an older agent
without deleting the asset.

### Packages

| Method | Path                                       | Description                                | Query Params |
| :----- | :----------------------------------------- | :----------------------------------------- | :----------- |
| `GET`  | `/packages/:name/:version/:release/assets` | List assets with a specific package build. | -            |

### Vulnerabilities

| Method | Path                           | Description                                               | Query Params                           |
| :----- | :----------------------------- | :-------------------------------------------------------- | :------------------------------------- |
| `GET`  | `/vulnerabilities`             | List the advisories a transaction fixed or introduced.    | **`machine_id`**, **`transaction_id`** |
| `GET`  | `/vulnerabilities/:cve/assets` | Report whether each active asset is exposed to a CVE.     | -                                      |

### Reports

| Method | Path                             | Description                          | Query Params                                |
| :----- | :------------------------------- | :----------------------------------- | :------------------------------------------ |
| `GET`  | `/reports/monthly`               | Monthly package update report.       | **`month`**, **`year`**                     |
| `GET`  | `/reports/anomalies`             | Detect unusual transaction patterns. | `days` (1-90), `severity` (low/medium/high) |
| `GET`  | `/reports/fixed-vulnerabilities` | Vulnerabilities fixed per day.       | `days` (default 30)                         |

### System

| Method | Path       | Description         |
| :----- | :--------- | :------------------ |
| `GET`  | `/version` | Get server version. |

## Error Responses

| Status | Meaning                                                                                       |
| :----- | :-------------------------------------------------------------------------------------------- |
| `400`  | A parameter or the body is missing or invalid.                                                |
| `401`  | The API key is missing, invalid or revoked.                                                   |
| `500`  | Internal failure. The message is generic, and the details are only in the server log.         |
