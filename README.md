# First setup.

```shell
make setup
```

After this review `infrastructure/local/.env` file and fill it with actual values.

# Start

```shell
make build
make up
```

# Install dependencies

Example:
```shell
make go-get p=github.com/go-sql-driver/mysql
make go-get p=github.com/go-chi/chi/v5@latest
make tidy
```

# Migrations

```
make migrate-create n=create_users_table
make up
make migrate-up
```