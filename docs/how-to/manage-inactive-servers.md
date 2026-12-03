# How to Remove Inactive Servers

When you decommission a server, its asset stays in the dashboard. Old assets make the vulnerability and package data
incorrect. Txlog Server can remove all inactive assets in one operation.

## When to Use This Operation

- You moved workloads and deleted the old virtual machines.
- The dashboard shows many inactive assets.
- You want to delete the data of servers that do not exist, to free database space.

## Remove the Inactive Assets

An asset is inactive if it did not send data (an execution or a transaction) in the last **15 days**.

> [!CAUTION]
> You cannot undo this operation. It permanently deletes all the data of each inactive asset:
>
> - the row in the `assets` table
> - the `executions`
> - the `transactions`
> - the `transaction_items`.

1. Open the **Admin Panel** (`/admin`).
2. Open the **Housekeeping** section.
3. Under **Cleanup Inactive Assets**, read the number of inactive assets.
4. Click the **Cleanup** button.
5. Accept the confirmation message.

## If You Remove an Asset by Mistake

A server that was off for more than 15 days can still be in use. You do not have to change the agent on that server.

When the agent runs again, it sends data to the Txlog server. The server then creates a new asset. The old history of
the asset does not come back.
