# How to Run Database Migrations

A new version of Txlog Server can change the database schema. Migrations apply these changes.

## Method 1: Automatic (Default)

The server applies all pending migrations when it starts. You do not have to do a manual step. If an earlier migration
failed and the database is in a dirty state, the server runs that migration again first.

If a migration fails, the server writes the error to the log and **continues to run**. After you deploy a version that
changes the schema, read the log.

## Method 2: Admin Panel

Use this method to see the pending migrations, or to run them without a restart.

1. Open the **Admin Panel** (`/admin`) as an administrator.
2. Open the **Migrations** section. It shows the current version and the status of each migration.
3. Click **Run All Migrations** and accept the confirmation message.
4. Make sure that the status of each migration is "Applied".

If the database is in a dirty state, the button is **Force Clean & Run**.

## Write a New Migration

Migrations are SQL files in `database/migrations/`. They are part of the binary (`go:embed`), and
[golang-migrate](https://github.com/golang-migrate/migrate) applies them.

- Write two files for each migration: `.up.sql` and `.down.sql`.
- Do not change a migration that is in a released version. Other databases have its version and do not run it again.
- Start the filenames with a prefix of 14 digits: `YYYYMMDDHHMMSS`.

```text
20260901143000_add_widget_table.up.sql
20260901143000_add_widget_table.down.sql
```

The prefix is the **version number** of the migration. golang-migrate reads it as a number, not as text. A short prefix
is a much smaller number:

- `20260901` is 20,260,901.
- `20260309201502` is 20,260,309,201,502.

As a result, a new migration with 8 digits comes **before** all the migrations with 14 digits. golang-migrate does not
run it and does not show an error.

Some old files have prefixes of 8 and 12 digits. Their order is correct, but do not copy them.

## Troubleshooting

- **"Dirty state"**: A migration failed. PostgreSQL cancelled all the changes of that file, so you do not have to undo
  them.
  1. Find the line `Migrations: failed to apply migrations: ...` in the server log.
  2. Correct the cause of the error.
  3. Restart the server, or click **Force Clean & Run**.
