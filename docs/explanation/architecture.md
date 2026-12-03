# Architecture Overview

Txlog Server is a central system. It collects, stores and shows the transaction logs and asset data that agents send.

## High-Level Architecture

The system has a **client-server** architecture:

1. **Agents (clients)**: They run on Linux servers that use RPM packages. They read the DNF/YUM transaction history and
   the system metadata. They send this data to the server as JSON over HTTP.
2. **Server**: One Go application. It receives the data, processes it and stores it in a relational database.
3. **Database**: PostgreSQL. It is the only place that holds the data.

```mermaid
graph LR
    A[Agent 1] -->|HTTP POST| LB[Load Balancer]
    B[Agent 2] -->|HTTP POST| LB
    LB --> S[Txlog Server]
    S -->|SQL| DB[(PostgreSQL)]
```

## Technology Stack

- **Language**: Go (Golang) 1.27+
- **Web framework**: Gin
- **Database**: PostgreSQL 13+
- **Frontend**: HTML that the server renders from Go templates, with Tailwind CSS and vanilla JS.
- **Scheduled jobs**: Go routines in the server, with distributed locks.

## Key Design Decisions

### 1. Asset Management (Logical and Physical Identity)

A server has a _logical_ identity (for example, "web-01") and a _physical_ identity (one installation of the OS). The
system must not confuse them.

- **Problem**: A new OS image on "web-01" gets a new `/etc/machine-id`. A simple system sees a new server, and the
  history of "web-01" stops.
- **Solution**: `models.UpsertAsset` (`models/asset_manager.go`) links the `hostname` (logical ID) to the `machine_id`
  (physical ID).
  - When a new `machine_id` reports with a known `hostname`, the system deactivates the old asset. Then it creates a new
    active asset.
  - As a result, the system keeps the full history of "web-01" and a record of each physical change.

### 2. Distributed Scheduler

The server has a scheduler (`scheduler/main.go`) for background tasks. Examples are the data retention cleanup and the
statistics calculation.

- **Problem**: A deployment can have more than one replica (for example, 3 replicas in Kubernetes). Only one replica
  must run the cleanup job at a time.
- **Solution**: **PostgreSQL advisory locks**.
  - `database.WithLock` runs each job that uses the database under `pg_try_advisory_lock`. The key of the lock is a hash
    of the job name.
  - The instance that gets the lock runs the job. The other instances stop immediately.
  - An advisory lock belongs to the session that took it. For this reason, the job keeps one connection for the lock
    until the job ends.
  - If an instance stops during a job, PostgreSQL closes the session and releases the lock. No old lock stays in the
    database.
  - The scheduler does not use an external system, such as Redis, and does not have a table of its own.

### 3. Database Queries with a Context

The server must continue to operate correctly under a heavy load.

- The queries of the dashboard pages and of the API read endpoints use the context of the request (`QueryContext`).
- If the client disconnects, the server cancels the query. As a result, an abandoned page does not keep a database
  connection busy.
- Controllers and scheduled jobs receive the database connection as a parameter. They do not use global state, and this
  makes tests easier.

### 4. Authentication Strategy

The system has different authentication methods for different users:

- **OIDC/LDAP**: For people who use the web interface. It connects to your identity provider.
- **API keys**: For agents and scripts that use `/v1`. They are mandatory when OIDC or LDAP is configured.
- **No authentication**: For local development or isolated networks.

## Security Principles

1. **Cookies**: All session and authentication cookies have the `SameSite=Lax` attribute. They also have the `Secure`
   attribute, except in debug mode (`GIN_MODE=debug`).
2. **CSRF**: Operations that change data do not use `GET` requests. The `SameSite=Lax` policy of the cookies protects
   these operations.
3. **Error messages**: API responses contain only generic error messages. The details of a database error or an internal
   error are only in the server log.
4. **TLS certificates**: The server always examines the TLS certificate of an OIDC provider or LDAP server. You cannot
   disable this.
5. **Destructive operations**: Only an administrator can delete an asset or run database migrations.
6. **Credentials**: The UI shows a mask of constant length in place of each secret value. As a result, the UI does not
   show the length of the secret.

## Data Flow from the Agent

1. The **agent** asks `GET /v1/transactions/ids` which transactions the server has.
2. The **agent** sends each missing transaction, with its items, to `POST /v1/transactions`.
3. The **agent** reports its execution to `POST /v1/executions`, with the OS, the agent version and the restart state.

The two `POST` handlers call `models.UpsertAsset` to create, update or replace the asset. They do this in the same
database transaction that stores the data.

## Data Flow to the Browser

1. The **user** opens the dashboard (`/`).
2. The **controller** queries the database. The monthly totals come from the `statistics` table, which the scheduler
   updates.
3. The **template engine** renders the HTML with the data.
4. The **browser** shows the page. Some panels, such as the anomaly report, then load their data from `/v1`.
