# Testing Strategy

This document explains how the Txlog Server test suite is organized and why. To run it, see
[How to Run Tests](../how-to/run-tests.md).

## A Real Database, Not Mocks

Most of the server's logic is SQL: which asset is active, which build is installed, what a transaction fixed. A mocked
database would accept a query that PostgreSQL rejects, so the tests run against a real one.

Two decisions keep that practical:

- **The suite prepares its own schema.** Each package with database tests calls `testdb.EnsureSchema` from `TestMain`,
  which applies the same migrations the server applies at startup. An empty database is enough, and every run also tests
  the migrations.
- **A missing database skips tests instead of failing them.** A contributor without PostgreSQL can still run the rest.
  `make test` provides a database and sets `TXLOG_TEST_REQUIRE_DB`, which turns an unreachable one into a failure, so a
  broken setup cannot pass as a successful run.

## What Each Package Tests

| Package              | What it covers                                                                              |
| :------------------- | :------------------------------------------------------------------------------------------ |
| `auth`               | Linking OIDC accounts, and reading LDAP names.                                              |
| `controllers`        | Dashboard pages, rendered with the real templates.                                          |
| `controllers/api/v1` | The REST API: what each endpoint stores, returns and refuses.                               |
| `database`           | Advisory locks, and running a failed migration again.                                       |
| `models`             | The asset lifecycle (`UpsertAsset`) and the topology templates.                             |
| `scheduler`          | Data retention, default schedules and dashboard statistics.                                 |
| `tests`              | Scenarios with several steps, such as an asset that is replaced and comes back.             |
| `util`               | Template functions. No database needed.                                                     |
| `vulnerabilities`    | Severity of an advisory, and the counts of fixed and introduced vulnerabilities.            |

HTTP handlers are tested through a Gin router with `httptest`, so a test sends a request and checks the response and the
stored rows. It does not call the functions behind the handler, which can change freely.

## Sharing One Database

All packages use the same `txlog_test` database, and Go runs packages in parallel. Each test therefore uses machine IDs
and hostnames with a prefix of its own (such as `scheduler-test-`), and deletes only those when it ends:

```go
func TestSomething(t *testing.T) {
    db := testdb.Open(t) // skips the test when PostgreSQL is unreachable
    defer db.Close()
    defer cleanupTestData(t, db)
    // ... test code
}
```

A test must not assume that a table is empty, or count rows that it did not create.

## What Makes a Good Test Here

A test should fail when behavior breaks, and only then. Prefer one that sends a request or calls an exported function
and checks the result. Avoid one that repeats the implementation, since it passes whatever the code does.
