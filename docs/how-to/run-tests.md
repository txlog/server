# How to Run Tests

Txlog Server has a comprehensive test suite covering models, controllers, and integration scenarios.

## Running All Tests

To run the entire test suite against a throwaway PostgreSQL container (requires Podman):

```bash
make test
```

To use a PostgreSQL of your own (see [Test Database](#test-database)):

```bash
go test ./...
```

## Running Specific Tests

To run tests for a specific package (e.g., models):

```bash
go test ./models -v
```

To run a specific test function:

```bash
go test ./models -v -run TestUpsertAsset
```

## Test Database

Most tests need PostgreSQL and are skipped when it is unreachable. `make test` provides it. Otherwise, the tests expect
a database named `txlog_test` on localhost. It can be empty, since the tests apply the migrations themselves.

1. **Create the Test Database**:

   ```bash
   createdb txlog_test
   ```

   _(Or use your preferred method to create a Postgres DB)_.

2. **Connection String**: The tests use the following default connection string:
   `host=localhost port=5432 user=postgres password=postgres dbname=txlog_test sslmode=disable`

   If your local setup is different, change `ConnString` in `internal/testdb/testdb.go`.

## Integration Tests

Integration tests in the `tests/` directory follow an asset through several steps, such as being replaced and
reactivated.

```bash
go test ./tests -v
```

For more details on the testing strategy, see
[Testing Strategy](../explanation/testing-strategy.md).
