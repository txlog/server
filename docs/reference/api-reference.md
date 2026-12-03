# API Reference

This document lists the endpoints of the Txlog Server API. For the full documentation, and to try the endpoints, use the
Swagger UI at `/swagger/index.html`.

## Base URL

`/v1`

## Authentication

- **Header**: `X-API-Key: <key>` or `Authorization: Bearer <key>`
- **When**: The header is mandatory only if the server uses OIDC or LDAP. The browser of a user who signed in to the
  dashboard does not use a key.

## Endpoints

Parameters in **bold** are mandatory.

### Assets (Machines)

| Method | Path                        | Description                            | Query Params                                                  |
| :----- | :-------------------------- | :------------------------------------- | :------------------------------------------------------------ |
| `GET`  | `/machines`                 | List active machines.                  | `os`, `agent_version` (empty: assets that never reported one) |
| `GET`  | `/machines/ids`             | Get machine IDs for a hostname.        | **`hostname`**                                                |
| `GET`  | `/assets/requiring-restart` | List the assets that you must restart. | -                                                             |

### Executions

| Method | Path          | Description                  | Query Params                                                |
| :----- | :------------ | :--------------------------- | :---------------------------------------------------------- |
| `GET`  | `/executions` | List a machine's executions. | **`machine_id`**, `success` (true/false), `limit`, `offset` |
| `POST` | `/executions` | Report a new execution.      | - (body: JSON execution object)                             |

### Transactions

| Method | Path                | Description                                     | Query Params                              |
| :----- | :------------------ | :---------------------------------------------- | :---------------------------------------- |
| `GET`  | `/transactions`     | List a machine's transactions.                  | **`machine_id`**, `limit`, `offset`       |
| `GET`  | `/transactions/ids` | Get the IDs of a host's completed transactions. | **`machine_id`**, **`hostname`**          |
| `POST` | `/transactions`     | Upload a transaction.                           | `replace` (body: JSON transaction object) |
| `GET`  | `/items`            | Get a transaction with its package changes.     | **`machine_id`**, `transaction_id`        |
| `GET`  | `/items/ids`        | Get the IDs of a transaction's package changes. | **`machine_id`**, `transaction_id`        |

`limit` is 100 by default and 500 at most. Without `transaction_id`, the `/items` endpoints use the machine's latest
transaction.

The `replace` parameter of `POST /transactions` is optional. It applies when the server has a transaction with the same
ID for that `machine_id`:

- Without `replace`, the server does not change the stored transaction. The response is `Transaction already exists`.
- With `replace=true`, the server updates the transaction and replaces its items with the items of the request. It does
  this in one database transaction.

The command `txlog build --force` of the agent sends `replace=true`. Use it to correct the data of a host that an older
agent recorded. You do not have to delete the asset.

### Packages

| Method | Path                                       | Description                                | Query Params |
| :----- | :----------------------------------------- | :----------------------------------------- | :----------- |
| `GET`  | `/packages/:name/:version/:release/assets` | List assets with a specific package build. | -            |

### Vulnerabilities

| Method | Path                           | Description                                            | Query Params                           |
| :----- | :----------------------------- | :----------------------------------------------------- | :------------------------------------- |
| `GET`  | `/vulnerabilities`             | List the advisories a transaction fixed or introduced. | **`machine_id`**, **`transaction_id`** |
| `GET`  | `/vulnerabilities/:cve/assets` | Report if a CVE affects each active asset.             | -                                      |

### Reports

| Method | Path                             | Description                        | Query Params                                |
| :----- | :------------------------------- | :--------------------------------- | :------------------------------------------ |
| `GET`  | `/reports/monthly`               | Monthly package update report.     | **`month`**, **`year`**                     |
| `GET`  | `/reports/anomalies`             | Find unusual transaction patterns. | `days` (1-90), `severity` (low/medium/high) |
| `GET`  | `/reports/fixed-vulnerabilities` | Vulnerabilities fixed per day.     | `days` (default 30)                         |

### System

| Method | Path       | Description         |
| :----- | :--------- | :------------------ |
| `GET`  | `/version` | Get server version. |

## Error Responses

| Status | Meaning                                                                             |
| :----- | :---------------------------------------------------------------------------------- |
| `400`  | A parameter or the body is missing or incorrect.                                    |
| `401`  | The API key is missing, incorrect or revoked.                                       |
| `500`  | Internal error. The message is generic, and the details are only in the server log. |
