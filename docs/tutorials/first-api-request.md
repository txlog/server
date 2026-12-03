# Your First API Request

In this tutorial, you will learn how to interact with the Txlog Server API. We will check the server version and
retrieve a list of registered machines.

## Prerequisites

- You have completed the [Getting Started](getting-started.md) tutorial.
- The server is running at `http://localhost:8080`.
- You have `curl` installed (or another API client like Postman).

## Authentication Note

By default, when running in development mode (without OIDC or LDAP configured), the API endpoints are **open** and do
not require an API key.

If you were running in production with authentication enabled, you would need to include the `X-API-Key` header in your
requests.

## Step 1: Check Server Version

The simplest endpoint to test is `/v1/version`. This confirms the API is responsive.

Run the following command:

```bash
curl http://localhost:8080/v1/version
```

**Expected Response:**

```json
{
  "version": "0.0-dev"
}
```

_(Note: `make run` builds a development version. Release builds answer with their number, such as `1.40.0`)._

## Step 2: List Machines

Now let's try to fetch data. The `/v1/machines` endpoint lists all active machines (assets) registered with the server.

```bash
curl http://localhost:8080/v1/machines
```

**Expected Response (Empty):**

If you just started the server with a fresh database, the list will be empty:

```json
[]
```

**Expected Response (With Data):**

If you have agents reporting data, the response will look like this:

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

`begin_time` is when the server first heard from the machine.

## Step 3: Filtering Results

You can filter machines by Operating System or Agent Version using query parameters. The value must be exactly what the
agent reported, with spaces encoded as `%20`.

Example: Filter by OS

```bash
curl "http://localhost:8080/v1/machines?os=AlmaLinux%209.4"
```

## Summary

You have successfully:

1. Connected to the API.
2. Retrieved the server version.
3. Queried the machines list.

For a complete list of available endpoints, visit the Swagger documentation at:
[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)
