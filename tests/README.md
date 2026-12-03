# Txlog Server Tests

This directory holds the tests that follow an asset through several steps. The other tests are next to the code they
test.

- [How to Run Tests](../docs/how-to/run-tests.md)
- [Testing Strategy](../docs/explanation/testing-strategy.md): what each package tests, and how to write a new test

## Test Files

- `integration_test.go`: an asset is created and then replaced.
- `asset_scenarios_test.go`: repeated replacements, rapid updates, reactivation, history and database constraints.
- `version_sort_key_test.go`: the SQL function that orders package versions.

## Test Database

`make test` starts a throwaway PostgreSQL container with Podman, runs the whole suite against it and removes it
afterwards.

To use a database of your own, create it and run `make test-nodb`:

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

To use other values, change `ConnString` in `internal/testdb/testdb.go`. There is no migration step: the tests apply the
migrations themselves.

## Troubleshooting

- **Tests are skipped with "PostgreSQL not available"**: check that the server is running (`pg_isready`) and accepts the
  credentials above (`psql -h localhost -U postgres -d txlog_test`).
- **"relation does not exist"**: the migrations did not apply. Check the failure reported by `TestMain`, and confirm that
  the `postgres` user owns `txlog_test` and may create tables in it.
