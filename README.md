# Database Migrations

This project uses **golang-migrate** to manage database schema changes.

## Prerequisites

Install the migration CLI:

### macOS

```bash
brew install golang-migrate
```

Verify the installation:

```bash
migrate -version
```

---

# Create a New Migration

Whenever you need to change the database schema (create a table, add/remove a column, create an index, etc.), create a new migration.

```bash
make migrate-create name=<migration_name>
```

Example:

```bash
make migrate-create name=add_users
```

This generates:

```text
migrations/
├── 000002_add_users.up.sql
└── 000002_add_users.down.sql
```

* Write the schema changes in the `.up.sql` file.
* Write the rollback statements in the `.down.sql` file.

---

# Apply Migrations

Run all pending migrations.

```bash
make migrate-up
```

---

# Roll Back the Last Migration

```bash
make migrate-down
```

---

# Reset Database (Development Only)

Drops all migrations and recreates the database schema.

```bash
make migrate-reset
```

> **Warning:** This deletes all data.

---

# Check Current Migration Version

```bash
make migrate-version
```

---

# Development Workflow

1. Create a migration.

   ```bash
   make migrate-create name=your_migration_name
   ```

2. Write the SQL in the generated `.up.sql` and `.down.sql` files.

3. Apply the migration.

   ```bash
   make migrate-up
   ```

4. Test your changes.

5. Commit the migration files to Git.

6. Deploy the application.

7. Run:

   ```bash
   make migrate-up
   ```

   on the target environment.

---

# Important Rules

* Never modify an existing migration after it has been committed or applied.
* Always create a new migration for every schema change.
* Commit every migration to Git.
* Never change the production database manually.
* Use migrations for all schema changes.

---

# First Time Setup

If starting from a fresh database:

```bash
make migrate-up
```

If you already created tables manually, recreate the database (or schema) before using migrations so the migration history starts clean.

---

# Make Commands

| Command                           | Description                           |
| --------------------------------- | ------------------------------------- |
| `make migrate-create name=<name>` | Create a new migration                |
| `make migrate-up`                 | Apply all pending migrations          |
| `make migrate-down`               | Roll back the latest migration        |
| `make migrate-reset`              | Reset the database (development only) |
| `make migrate-version`            | Show the current migration version    |
