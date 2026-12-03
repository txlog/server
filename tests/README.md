# Txlog Server Tests

This directory has the tests that follow an asset through more than one step. The other tests are in the same directory
as the code that they test.

- [How to Run Tests](../docs/how-to/run-tests.md)
- [Testing Strategy](../docs/explanation/testing-strategy.md): the subject of each package, and how to write a new test

## Test Files

- `integration_test.go`: The server creates an asset and then replaces it.
- `asset_scenarios_test.go`: Many replacements, fast updates, reactivation, history and database constraints.
- `version_sort_key_test.go`: The SQL function that sorts package versions.

## Test Database

`make test` starts a temporary PostgreSQL container with Podman, runs all the tests and then removes the container.

To use your own PostgreSQL, create a database and run `make test-nodb`:

```bash
createdb -U postgres txlog_test
make test-nodb
```

| Setting  | Value        |
| :------- | :----------- |
| Host     | `localhost`  |
| Port     | `5432`       |
| User     | `postgres`   |
| Password | `postgres`   |
| Database | `txlog_test` |

To use different values, change `ConnString` in `internal/testdb/testdb.go`. The tests apply the migrations, so the
database can be empty.

## Troubleshooting

- **The tests skip with "PostgreSQL not available"**: Make sure that PostgreSQL runs (`pg_isready`). Then make sure that
  it accepts the credentials in the table (`psql -h localhost -U postgres -d txlog_test`).
- **"relation does not exist"**: The migrations failed. Read the error from `TestMain`. Make sure that the `postgres`
  user owns `txlog_test` and can create tables in it.
