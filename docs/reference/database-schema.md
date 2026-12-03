# Database Schema Reference

This document provides a reference for the Txlog Server database schema.

`TIMESTAMPTZ` is short for `TIMESTAMP WITH TIME ZONE`. `created_at` columns hold when the row was inserted.

## Agent Data

### `assets`

Central registry of all managed assets. Tracks asset replacements by linking `hostname` (logical) with `machine_id`
(physical). The pair is unique.

| Column              | Type        | Nullable | Description                                                         |
| :------------------ | :---------- | :------- | :------------------------------------------------------------------ |
| `asset_id`          | SERIAL      | No       | Primary Key (Surrogate).                                            |
| `hostname`          | TEXT        | No       | Logical name (e.g., `web-01`).                                      |
| `machine_id`        | TEXT        | No       | ID of the OS installation (`/etc/machine-id`).                      |
| `first_seen`        | TIMESTAMPTZ | No       | When first reported.                                                |
| `last_seen`         | TIMESTAMPTZ | No       | Most recent activity.                                               |
| `is_active`         | BOOLEAN     | No       | `TRUE` if currently active for this hostname and machine ID.        |
| `created_at`        | TIMESTAMPTZ | No       |                                                                     |
| `deactivated_at`    | TIMESTAMPTZ | Yes      | When replaced by another asset.                                     |
| `os`                | TEXT        | Yes      | Operating system, from the last execution.                          |
| `agent_version`     | TEXT        | Yes      | Version of Txlog Agent, from the last execution.                    |
| `needs_restarting`  | BOOLEAN     | Yes      | Whether the machine must be restarted, from the last execution.     |
| `restarting_reason` | TEXT        | Yes      | Why it must be restarted.                                           |

### `executions`

Records of agent executions (check-ins).

| Column                   | Type        | Nullable | Description                                     |
| :----------------------- | :---------- | :------- | :---------------------------------------------- |
| `id`                     | SERIAL      | No       | Primary Key.                                    |
| `machine_id`             | TEXT        | No       | Machine that ran the agent (no foreign key).    |
| `hostname`               | TEXT        | No       | Hostname at time of execution.                  |
| `executed_at`            | TIMESTAMPTZ | No       | Time of execution.                              |
| `success`                | BOOLEAN     | No       | Whether execution succeeded.                    |
| `details`                | TEXT        | Yes      | Error messages or details.                      |
| `transactions_processed` | INTEGER     | Yes      | Transactions the agent read.                    |
| `transactions_sent`      | INTEGER     | Yes      | Transactions the agent sent to the server.      |
| `agent_version`          | TEXT        | Yes      | Version of Txlog Agent.                         |
| `os`                     | TEXT        | Yes      | Operating System name/version.                  |
| `needs_restarting`       | BOOLEAN     | Yes      | Whether the machine had to be restarted.        |
| `restarting_reason`      | TEXT        | Yes      | Why it had to be restarted.                     |

### `transactions`

DNF/YUM transactions (install, update, remove). The primary key is (`transaction_id`, `machine_id`).

| Column                 | Type          | Nullable | Description                                                       |
| :--------------------- | :------------ | :------- | :---------------------------------------------------------------- |
| `transaction_id`       | INTEGER       | No       | Transaction ID in the machine's DNF history.                      |
| `machine_id`           | TEXT          | No       | Machine that ran the transaction.                                 |
| `hostname`             | TEXT          | Yes      | Hostname at the time.                                             |
| `begin_time`           | TIMESTAMPTZ   | Yes      | Start of transaction.                                             |
| `end_time`             | TIMESTAMPTZ   | Yes      | End of transaction.                                               |
| `actions`              | TEXT          | Yes      | Summary of actions.                                               |
| `altered`              | TEXT          | Yes      | Number of packages altered.                                       |
| `user`                 | TEXT          | Yes      | User who ran the command.                                         |
| `return_code`          | TEXT          | Yes      | Exit code.                                                        |
| `release_version`      | TEXT          | Yes      | Distribution release the transaction ran against.                 |
| `command_line`         | TEXT          | Yes      | Command executed (e.g., `dnf update`).                            |
| `comment`              | TEXT          | Yes      | Comment given to DNF.                                             |
| `scriptlet_output`     | TEXT          | Yes      | Output of the package scriptlets.                                 |
| `vulns_fixed`          | INTEGER       | Yes      | Advisories the transaction fixed.                                 |
| `vulns_introduced`     | INTEGER       | Yes      | Advisories the transaction introduced.                            |
| `critical_vulns_fixed` | INTEGER       | Yes      | Critical advisories the transaction fixed.                        |
| `risk_score_mitigated` | NUMERIC(10,2) | Yes      | CVSS scores fixed minus those introduced.                         |

The last four are calculated by the OSV update job. See
[How Vulnerability Counts Work](../how-to/manage-osv-vulnerabilities.md#how-vulnerability-counts-work).

### `transaction_items`

Individual packages affected in a transaction.

| Column           | Type    | Nullable | Description                                      |
| :--------------- | :------ | :------- | :----------------------------------------------- |
| `item_id`        | SERIAL  | No       | Primary Key.                                     |
| `transaction_id` | INTEGER | Yes      | FK to `transactions`, together with `machine_id`. |
| `machine_id`     | TEXT    | Yes      | FK to `transactions`.                            |
| `action`         | TEXT    | Yes      | What happened to this build (see below).         |
| `package`        | TEXT    | Yes      | Package name.                                    |
| `version`        | TEXT    | Yes      | Package version.                                 |
| `release`        | TEXT    | Yes      | Package release.                                 |
| `epoch`          | TEXT    | Yes      | Package epoch.                                   |
| `arch`           | TEXT    | Yes      | Package architecture.                            |
| `repo`           | TEXT    | Yes      | Repository of the package.                       |
| `from_repo`      | TEXT    | Yes      | Repository it was originally installed from.     |

The actions that count as a package change are:

- **Build installed**: `Install`, `Upgrade`, `Downgrade`, `Reinstall`.
- **Build removed**: `Removed`, `Upgraded`, `Downgraded`, `Obsoleted`.

### `mv_package_listing`

Materialized view behind the Packages page, refreshed every 5 minutes. It holds `package`, `version`, `release`, `arch`,
`repo`, `other_versions_count` and `machine_count`.

### `statistics`

Totals shown on the dashboard, calculated by the statistics job.

| Column       | Type          | Nullable | Description                              |
| :----------- | :------------ | :------- | :--------------------------------------- |
| `name`       | TEXT          | No       | Primary Key (e.g., `executions-30-days`). |
| `value`      | INTEGER       | No       | Current total.                           |
| `percentage` | NUMERIC(10,2) | Yes      | Change from the previous period.         |
| `updated_at` | TIMESTAMPTZ   | Yes      | When it was calculated.                  |

## Vulnerabilities

Both tables are filled by the OSV update job.

### `vulnerabilities`

| Column       | Type          | Nullable | Description                                                      |
| :----------- | :------------ | :------- | :--------------------------------------------------------------- |
| `id`         | VARCHAR(100)  | No       | Primary Key. Advisory ID (e.g., `ALSA-2024:5529`).               |
| `summary`    | TEXT          | Yes      | Advisory summary.                                                |
| `severity`   | VARCHAR(20)   | Yes      | `CRITICAL`, `HIGH`, `MEDIUM`, `LOW` or `UNKNOWN`.                |
| `cvss_score` | NUMERIC(10,2) | Yes      | CVSS score.                                                      |
| `upstream`   | TEXT[]        | Yes      | CVEs the advisory covers.                                        |

### `package_vulnerabilities`

Which advisories affect which package builds. All columns form the primary key.

| Column             | Type         | Nullable | Description                              |
| :----------------- | :----------- | :------- | :--------------------------------------- |
| `package_name`     | VARCHAR(255) | No       | Package name.                            |
| `version`          | VARCHAR(255) | No       | Package version.                         |
| `release`          | VARCHAR(255) | No       | Package release.                         |
| `vulnerability_id` | VARCHAR(100) | No       | FK to `vulnerabilities`.                 |
| `ecosystem`        | VARCHAR(255) | No       | OSV ecosystem (e.g., `AlmaLinux:9`).     |

## Topology

See [Topology Matching Engine](../explanation/topology-matching-engine.md) for how these tables are used.

### `topology_patterns`

| Column             | Type        | Nullable | Description                                             |
| :----------------- | :---------- | :------- | :------------------------------------------------------ |
| `id`               | SERIAL      | No       | Primary Key.                                            |
| `template`         | TEXT        | No       | Hostname template (e.g., `:env:any:svc:any:seq`).       |
| `compiled_pattern` | TEXT        | No       | Regular expression compiled from the template.          |
| `seq_group_index`  | INTEGER     | Yes      | Capture group of the `:seq` tag, if there is one.       |
| `display_order`    | INTEGER     | No       | Lower numbers are tried first.                          |
| `created_at`       | TIMESTAMPTZ | No       |                                                         |

### `environment_names`

| Column        | Type        | Nullable | Description                                                      |
| :------------ | :---------- | :------- | :--------------------------------------------------------------- |
| `id`          | SERIAL      | No       | Primary Key.                                                     |
| `match_value` | TEXT        | No       | Unique. Text to find in the hostname, alternatives separated by a pipe. |
| `name`        | TEXT        | No       | Display name.                                                    |
| `created_at`  | TIMESTAMPTZ | No       |                                                                  |

### `service_names`

The columns of `environment_names`, plus:

| Column     | Type    | Nullable | Description                                  |
| :--------- | :------ | :------- | :------------------------------------------- |
| `has_pods` | BOOLEAN | No       | Whether the service's assets have pods.      |

### `service_environments`

The environments each service exists in. Both columns form the primary key.

| Column                | Type    | Nullable | Description                |
| :-------------------- | :------ | :------- | :------------------------- |
| `service_name_id`     | INTEGER | No       | FK to `service_names`.     |
| `environment_name_id` | INTEGER | No       | FK to `environment_names`. |

## Access

### `users`

Dashboard users (OIDC/LDAP).

| Column          | Type         | Nullable | Description                                                  |
| :-------------- | :----------- | :------- | :----------------------------------------------------------- |
| `id`            | SERIAL       | No       | Primary Key.                                                 |
| `sub`           | VARCHAR(255) | No       | Unique. Subject from the OIDC provider, or `ldap:<username>`. |
| `email`         | VARCHAR(255) | No       | Unique. User email.                                          |
| `name`          | VARCHAR(255) | No       | Display name.                                                |
| `picture`       | VARCHAR(512) | Yes      | Address of the user's picture.                               |
| `is_active`     | BOOLEAN      | Yes      | Login permission flag.                                       |
| `is_admin`      | BOOLEAN      | Yes      | Full access flag.                                            |
| `created_at`    | TIMESTAMPTZ  | Yes      |                                                              |
| `updated_at`    | TIMESTAMPTZ  | Yes      | When the row last changed.                                   |
| `last_login_at` | TIMESTAMPTZ  | Yes      | When the user last signed in.                                |

### `user_sessions`

| Column       | Type        | Nullable | Description                            |
| :----------- | :---------- | :------- | :------------------------------------- |
| `id`         | VARCHAR(64) | No       | Primary Key. Value of the session cookie. |
| `user_id`    | INTEGER     | No       | FK to `users`.                         |
| `created_at` | TIMESTAMPTZ | Yes      |                                        |
| `expires_at` | TIMESTAMPTZ | No       | When the session ends.                 |
| `is_active`  | BOOLEAN     | Yes      | `FALSE` after the user signs out.      |

### `api_keys`

API keys for agent authentication.

| Column         | Type         | Nullable | Description                              |
| :------------- | :----------- | :------- | :--------------------------------------- |
| `id`           | SERIAL       | No       | Primary Key.                             |
| `name`         | VARCHAR(255) | No       | Human-readable name.                     |
| `key_hash`     | VARCHAR(64)  | No       | Unique. Hashed key (SHA-256).            |
| `key_prefix`   | VARCHAR(16)  | No       | First few chars of key.                  |
| `created_at`   | TIMESTAMP    | No       |                                          |
| `created_by`   | INTEGER      | Yes      | FK to `users`.                           |
| `last_used_at` | TIMESTAMP    | Yes      | When a request last used the key.        |
| `is_active`    | BOOLEAN      | No       | `FALSE` after the key is revoked.        |
