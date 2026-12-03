# How to Manage API Keys

Agents use API keys to authenticate with Txlog Server when they send data. This guide shows how to create, revoke and
delete the keys.

## Prerequisites

- You can sign in as an administrator, through OIDC or LDAP.
- The server has authentication. Without OIDC or LDAP, the agents do not use API keys.

## Create an API Key

1. Open the **Admin Panel** (`/admin`).
2. Open the **API Keys** section.
3. Click **Generate New Key**.
4. In **Key Name**, enter a name with a minimum of 3 characters (for example, "Production Cluster A").
5. Click **Generate Key**.
6. Copy the API key (`txlog_...`).

> [!IMPORTANT]
> Copy the key before you close the window. The server does not show it again.

## Revoke an API Key

An agent cannot use a revoked key, but the key stays in the list for audits.

1. In the **API Keys** section, find the key.
2. Click **Revoke**.
3. Click **Revoke Key**.

The status of the key changes to `Revoked`. Agents that use this key get the error `401 Unauthorized` immediately.

## Delete an API Key

This operation removes the key from the database permanently.

1. In the **API Keys** section, find the key.
2. Click **Delete**.
3. Click **Delete Permanently**.

## Use the API Key

Set the `TXLOG_API_KEY` environment variable on the agent, or the equivalent option in the agent configuration.
