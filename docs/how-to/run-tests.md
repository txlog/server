# How to Run Tests

## Run All Tests

This command starts a temporary PostgreSQL container and runs all the tests. You must have Podman.

```bash
make test
```

To use your own PostgreSQL (see [Test Database](#test-database)):

```bash
go test ./...
```

## Run Specific Tests

To run the tests of one package (for example, `models`):

```bash
go test ./models -v
```

To run one test function:

```bash
go test ./models -v -run TestUpsertAsset
```

## Test Database

Most of the tests use PostgreSQL. If they cannot connect to it, they skip. `make test` starts the database for you.

To use your own PostgreSQL:

1. Create an empty database with the name `txlog_test`. The tests apply the migrations.

   ```bash
   createdb txlog_test
   ```

2. Make sure that the database accepts this connection string:
   `host=localhost port=5432 user=postgres password=postgres dbname=txlog_test sslmode=disable`

If you must use different values, change `ConnString` in `internal/testdb/testdb.go`.

## Integration Tests

The tests in the `tests/` directory follow an asset through more than one step. For example, the server replaces an
asset and then activates it again.

```bash
go test ./tests -v
```

To learn about the structure of the tests, see [Testing Strategy](../explanation/testing-strategy.md).
