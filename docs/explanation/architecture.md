# Architecture Overview

Txlog Server is a centralized system designed to collect, store, and visualize transaction logs and asset data from
distributed agents.

## High-Level Architecture

The system follows a classic **Client-Server** architecture:

1. **Agents (Clients)**: Installed on servers (Linux RPM-based). They collect DNF/YUM transaction history and system
   metadata and push it to the server via HTTP/JSON.
2. **Server**: A monolithic Go application that receives data, processes it, and stores it in a relational database.
3. **Database**: PostgreSQL serves as the single source of truth for all data.

```mermaid
graph LR
    A[Agent 1] -->|HTTP POST| LB[Load Balancer]
    B[Agent 2] -->|HTTP POST| LB
    LB --> S[Txlog Server]
    S -->|SQL| DB[(PostgreSQL)]
```

## Technology Stack

- **Language**: Go (Golang) 1.27+
- **Web Framework**: Gin (High-performance HTTP web framework)
- **Database**: PostgreSQL 13+
- **Frontend**: Server-side rendered HTML (Go Templates) with Tailwind CSS and vanilla JS.
- **Scheduling**: Internal Go routines with distributed locking.

## Key Design Decisions

### 1. Asset Management (Logical vs. Physical Identity)

One of the core challenges in infrastructure monitoring is distinguishing between a _logical_ server (e.g., "web-01")
and its _physical_ instantiation.

- **Problem**: If "web-01" is re-imaged, it generates a new `/etc/machine-id`. To a naive system, this looks like a new
  server, breaking history continuity.
- **Solution**: `models.UpsertAsset` (`models/asset_manager.go`) links `hostname` (logical ID) with
  `machine_id` (physical ID).
  - When a new `machine_id` reports with an existing `hostname`, the system automatically "deactivates" the old asset
    and creates a new active one.
  - This preserves the history of "web-01" across re-installations while maintaining an accurate audit trail of physical
    changes.

### 2. Distributed Scheduler

The server includes a built-in scheduler (`scheduler/main.go`) for background tasks like data retention cleanup and
statistics calculation.

- **Challenge**: In a high-availability deployment (e.g., Kubernetes with 3 replicas), we cannot have all 3 instances
  running the cleanup job simultaneously.
- **Solution**: **PostgreSQL advisory locks**.
  - `database.WithLock` wraps every job that touches the database in `pg_try_advisory_lock`, keyed by a hash of the job
    name. The instance that takes the lock runs the job; the others return immediately.
  - The lock is held on a connection pinned for the duration of the job, because an advisory lock belongs to the
    session that took it.
  - That session is also what makes the lock self-cleaning: if an instance dies mid-job, PostgreSQL releases the lock
    when the backend goes away. There is no stale lock for the next run to trip over, and nothing to reap.
  - The scheduler therefore needs no external dependency such as Redis, and no table of its own.

### 3. Context-Aware Database Operations

To ensure system resilience under heavy load and prevent resource exhaustion:

- The queries behind the dashboard pages and the API's read endpoints carry the request's context (`QueryContext`).
- They are canceled if the client disconnects, so an abandoned page does not keep a database connection busy.
- The architecture uses dependency injection for database connections, decoupling controllers and scheduled jobs from
  global state and improving testability.

### 4. Authentication Strategy

The system supports a hybrid authentication model to cater to different user needs:

- **OIDC/LDAP**: For Humans (web interface). Integrates with enterprise identity providers.
- **API keys**: For agents and scripts (`/v1`), required as soon as OIDC or LDAP is configured.
- **No-Auth Mode**: For local development or isolated networks, reducing friction during initial setup.

## Security Principles

The server implements several layers of security hardening:

1. **Cookie Security**: All session and authentication cookies are protected with `SameSite=Lax`. Cookies are
   also marked as `Secure`, except in debug mode (`GIN_MODE=debug`).
2. **CSRF Mitigation**: State-mutating operations use `POST` requests, which are protected by the `SameSite=Lax` cookie
   policy.
3. **No-Leak Error Handling**: API responses to clients use generic error messages. Detailed database or internal errors
   are only visible in server-side logs.
4. **Mandatory TLS Verification**: The server always verifies TLS certificates when connecting to external OIDC
   providers or LDAP servers. Insecure "skip verify" modes are not supported.
5. **RBAC for Destructive Actions**: Destructive operations, such as deleting an asset or running database migrations,
   are strictly restricted to the Administrator role.
6. **Credential Masking**: Sensitive configuration values are masked in the UI with fixed-length strings to prevent
   leaking credential lengths.

### Ingestion Pipeline

1. **Agent** asks `GET /v1/transactions/ids` which transactions the server already has.
2. **Agent** sends each missing transaction, with its items, to `POST /v1/transactions`.
3. **Agent** reports the run itself to `POST /v1/executions`, with the OS, agent version and restart state.
4. Both `POST` handlers call `models.UpsertAsset` to create, update or replace the asset, in the same database
   transaction as the data they store.

### Visualization

1. **User** requests the dashboard (`/`).
2. **Controller** queries the database. Monthly totals come from the `statistics` table, which the scheduler updates.
3. **Template Engine** renders the HTML with the data.
4. **Browser** displays the page. A few panels, such as the anomaly report, then load their data from `/v1`.
