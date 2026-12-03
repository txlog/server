# Understanding the Data Model

This document explains the conceptual data model of Txlog Server and how different entities relate to each other.

## Core Entities

### 1. Asset (The "Who")

An **Asset** represents a managed machine. It is the central entity to which all other data is attached.

- **Key Concept**: Separation of `Hostname` and `MachineID`.
- **Hostname**: The stable, human-readable name (e.g., `db-prod-01`).
- **MachineID**: The unique identifier of the OS installation.
- **Lifecycle**: An asset is "Active" until its Hostname reports with another MachineID, or its MachineID with another
  Hostname. The old asset then becomes "Inactive".

### 2. Execution (The "When")

An **Execution** represents a single "check-in" or "run" of the Txlog Agent.

- It captures the state of the machine at a specific point in time.
- It acts as a heartbeat.
- Contains metadata like Agent Version, OS Version, and Success/Failure status.

### 3. Transaction (The "What")

A **Transaction** corresponds to a specific DNF/YUM operation (e.g., "Update 5 packages").

- Linked to a specific Asset (via MachineID).
- Contains the command line run (e.g., `dnf update -y`).
- Contains the user who ran it.

### 4. Transaction Item (The "Details")

A **Transaction Item** is a granular record of a single package being changed within a Transaction.

- Example: upgrading `openssl` from `3.0.7` to `3.2.2` records two items, `Upgrade` for `3.2.2` (the build installed)
  and `Upgraded` for `3.0.7` (the build replaced).
- Allows for fine-grained querying (e.g., "Find all servers running openssl 1.1.1").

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

## Design Considerations

### Why Composite Keys?

You might notice that `transactions` use a composite primary key (`transaction_id`, `machine_id`).

- **Reason**: The `transaction_id` comes from the DNF history on the client machine. It is unique _per
  machine_ but not globally.
- **Impact**: To uniquely identify a transaction globally, we must combine the local ID with the machine's unique ID.

### Why Keep History?

The system is designed to be an **Audit Log**.

- Assets hold the current state and are updated on every report. Transactions and Executions record what happened.
- A stored Transaction is not changed when the agent sends it again, unless the agent asks for it with `replace=true`.
  Only its vulnerability counts are recalculated.
- History is deleted by [data retention](../how-to/configure-data-retention.md), by the
  [inactive asset cleanup](../how-to/manage-inactive-servers.md), or together with the asset.
