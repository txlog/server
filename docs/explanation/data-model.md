# The Data Model

This document explains the entities of Txlog Server and the relations between them.

## Core Entities

### 1. Asset (The "Who")

An **asset** is a managed machine. All other data belongs to an asset.

- **Hostname**: The stable name that people use (for example, `db-prod-01`).
- **MachineID**: The unique identifier of the OS installation.
- **Life cycle**: An asset is active until its hostname reports with a different MachineID. An asset also becomes
  inactive when its MachineID reports with a different hostname.

### 2. Execution (The "When")

An **execution** is one run of the Txlog Agent.

- It records the state of the machine at that time.
- It shows that the machine operates.
- It contains the agent version, the OS version and the result of the run.

### 3. Transaction (The "What")

A **transaction** is one DNF/YUM operation (for example, an update of 5 packages).

- It belongs to one asset, through the MachineID.
- It contains the command (for example, `dnf update -y`).
- It contains the user who ran the command.

### 4. Transaction Item (The "Details")

A **transaction item** records the change of one package in a transaction.

- Example: an upgrade of `openssl` from `3.0.7` to `3.2.2` records two items. The item `Upgrade` is for `3.2.2`, the
  build that DNF installed. The item `Upgraded` is for `3.0.7`, the build that DNF replaced.
- With these items, you can find, for example, all servers that run openssl 1.1.1.

## Entity Relationships

```mermaid
erDiagram
    ASSET ||--o{ EXECUTION : "reports"
    ASSET ||--o{ TRANSACTION : "performs"
    TRANSACTION ||--|{ TRANSACTION_ITEM : "contains"

    ASSET {
        string hostname
        string machine_id
        boolean is_active
    }

    EXECUTION {
        timestamp executed_at
        boolean success
    }

    TRANSACTION {
        int id
        string command
        string user
    }

    TRANSACTION_ITEM {
        string package
        string version
        string action
    }
```

## Design Decisions

### Why Composite Keys?

The primary key of `transactions` has two columns: `transaction_id` and `machine_id`.

- **Reason**: The `transaction_id` comes from the DNF history of the machine. It is unique only on that machine.
- **Result**: The two columns together identify one transaction in the full system.

### Why Keep History?

The system is an **audit log**.

- An asset holds the current state, and each report updates it. Transactions and executions record what occurred.
- The agent can send a stored transaction again. The server changes it only if the request has `replace=true`.
- The server calculates the vulnerability counts of a transaction again after an OSV update.
- These operations delete history: [data retention](../how-to/configure-data-retention.md), the
  [inactive asset cleanup](../how-to/manage-inactive-servers.md) and the removal of an asset.
