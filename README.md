# First setup.

```shell
make setup
```

After this review .env file and fill it with actual values.

# Start

```shell
make build
make up
```

# Install dependencies

```shell
make go-get p=github.com/go-sql-driver/mysql
make go-get p=github.com/go-chi/chi/v5@latest
make tidy
```