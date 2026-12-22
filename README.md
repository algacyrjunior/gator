# Gator

A multi-user command line tool for aggregating RSS feeds and viewing the posts.

## Installation

Make sure you have the latest [Go toolchain] as well as a local Postgres database.

```sh
$ go install ./...
```

## Config

Create a config file in your home directory, `~/.gatorconfig.json`, with the following content:

```json
{
    "db_url": "postgres://username:password@localhost:5432/database?sslmode=disable"
}
```

>[!WARNING] Replace the values with your database connection string.

## Migration

Install Goose
```sh
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Run `goose -version` to make sure it's installed correctly.

From the `sql/schema` directory run:
```sh
goose postgres "postgres://username:password@localhost:5432/database?" up
```

>[!WARNING] Replace the values with your database connection string.

## Usage

Register a new user:

```sh
gator register <name>
```

Add a feed:
```sh
gator addfeed <name> <url>
```

Start the aggregator:

```sh
gator agg 30s
```

View the posts:

```sh
gator browse [limit]
```

There are a few other commands you'll need as well:

- `gator login <name>`: Log in as a registered user
- `gator users`: List all users
- `gator feeds`: List all feeds
- `gator follow <url>`: Follow a feed that already exists in the database
- `gator unfollow <url>`: Unfollow a feed that already exists in the database
- `gator following`: List the feeds followed by the logged user

