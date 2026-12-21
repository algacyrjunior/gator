# gator

Gator is an RSS feed aggregator CLI.
Add your favorite feeds and follow them from your terminal.

## Requirements

- Postgres
- Go

## Installation

`$ go install`

## Config

- Create a config file in your home directory, `~/.gatorconfig.json`, with the following content:
```json
{
    "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
}
```

- Connect to the database server:
    - Mac: `psql postgres`
    - Linux: `sudo -u postgres psql`

You should see a new prompt that looks like this:
```psql
postgres=#
```

- Create a new database. I called mine `gator`:
```psql
CREATE DATABASE gator;
```

- Connect to the new database:
```psql
\c gator
```

You should see a new prompt that looks like this:
```psql
gator=#
```

- Set the postgres database user's password (Linux / WSL only):
```psql
ALTER USER postgres WITH PASSWORD 'postgres';
```

You can type `exit` or `\q` to leave the psql shell.

## DB Migration

Install Goose
```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```
Run `goose -version` to make sure it's installed correctly.

Change to `sql/schema` directory and run the up migration:
```bash
cd sql/schema

# macOS
goose postgres "postgres://<your_username>:@localhost:5432/gator" up

# Linux
goose postgres "postgres://postgres:postgres@localhost:5432/gator" up
```

## Command Examples

```bash
gator register <username>
gator login <username>
gator users

gator addfeed <name> <url>
gator feeds
gator follow <feed_url>
gator unfollow <feed_url>

# Background process that scrapes posts from the followed feeds.
gator agg <time_between_reqs>
# <time_between_reqs> expects duration strings.
# A duration string is a possibly signed sequence of decimal numbers, each with
# optional fraction and a unit suffix, such as "300ms", "-1.5h" or "2h45m".
# Valid time units are "ns", "us" (or "µs"), "ms", "s", "m", "h".

gator browse [limit]
```
