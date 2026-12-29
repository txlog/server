# Your First API Request

In this tutorial, you use the Txlog Server API to get the server version and a list of machines.

## Prerequisites

- You did the [Getting Started](getting-started.md) tutorial.
- The server runs at `http://localhost:8080`.
- You have `curl` (or a different API client, such as Postman).

## Authentication

The server of the Getting Started tutorial has no OIDC or LDAP configuration. As a result, its API is **open**, and you
do not use an API key.

On a server with authentication, add the `X-API-Key` header to each request.

## Step 1: Get the Server Version

The `/v1/version` endpoint shows that the API operates. Run this command:

```bash
curl http://localhost:8080/v1/version
```

**Response:**

```json
{
  "version": "0.0-dev"
}
```

`make run` builds a development version. A released version answers with its number (for example, `26.12.0`).

## Step 2: List the Machines

The `/v1/machines` endpoint lists all the active machines (assets):

```bash
curl http://localhost:8080/v1/machines
```

**Response of a new server:**

The database is new, so the list is empty:

```json
[]
```

**Response of a server with data:**

If agents send data to the server, the response looks like this:

```json
[
  {
    "hostname": "server-01",
    "machine_id": "a1b2c3d4e5f678901234567890abcdef",
    "begin_time": "2026-01-15T10:30:00Z"
  },
  {
    "hostname": "laptop-dev",
    "machine_id": "f1e2d3c4b5a609876543210987fedcba",
    "begin_time": "2026-02-03T08:12:45Z"
  }
]
```

`begin_time` is the time of the first data from the machine.

## Step 3: Filter the Results

You can filter the machines by operating system (`os`) or by agent version (`agent_version`). Use the exact value that
the agent reported. Write each space as `%20`.

For example, to filter by operating system:

```bash
curl "http://localhost:8080/v1/machines?os=AlmaLinux%209.4"
```

## Summary

In this tutorial:

1. You connected to the API.
2. You got the server version.
3. You got the list of machines.

For all the endpoints, see the Swagger documentation at
[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)
