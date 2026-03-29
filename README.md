# Gator

A simple RSS feed aggregator CLI in Go that stores users, feeds, follows, and posts in PostgreSQL.

## Prerequisites

- Go (1.20+ recommended)
- PostgreSQL (13+ recommended)
- Git (for source control and pushing to GitHub)

> Note: Go programs compile to static binaries. Use `go build` or `go install` to produce a standalone binary (`gator`) in your `$GOBIN`.

## Install

1. Clone repository:
```bash
git clone https://github.com/<your-github-username>/gator.git
cd gator
```

2. Build locally (development):
```bash
go run . <command> [args]
```

3. Install CLI globally (production-style):
```bash
go install github.com/PawelBijok/gator@latest
```

4. Verify installation:
```bash
gator --help  # currently the app prints errors if no command, but binary exists
```

## Database setup

Create database (example):
```bash
createdb gator_dev
```

Apply schema (simple SQL migration):
```bash
psql -d gator_dev -f sql/schema/001_users.sql
psql -d gator_dev -f sql/schema/002_feeds.sql
psql -d gator_dev -f sql/schema/003_feed_follows.sql
psql -d gator_dev -f sql/schema/004_feed_fetched_at.sql
psql -d gator_dev -f sql/schema/005_posts.sql
```

Alternatively, use the provided `docker-compose.yml` to run Postgres and then apply schema.

## Config file

The app reads config from `$HOME/.gatorconfig.json` (required).

Example config file:
```json
{
  "db_url": "postgres://postgres:password@localhost:5432/gator_dev?sslmode=disable",
  "username": ""
}
```

Create it:
```bash
cat > ~/.gatorconfig.json <<'EOF'
{
  "db_url": "postgres://postgres:password@localhost:5432/gator_dev?sslmode=disable",
  "username": ""
}
EOF
```

## Run

- Development run:
```bash
go run . register alice
go run . login alice
go run . addfeed "TechCrunch" "https://techcrunch.com/feed/"
go run . agg 30s        # aggregate every 30 seconds (blocking)
go run . browse 5
```

- Production (installed binary):
```bash
gator register alice
gator login alice
gator addfeed "TechCrunch" "https://techcrunch.com/feed/"
gator follow "https://techcrunch.com/feed/"
gator following
gator browse 10
gator feeds
gator users
```

## Commands

- `register <username>`: create user and set as current
- `login <username>`: select existing user
- `reset`: deletes all users (dangerous)
- `users`: list users
- `agg <duration>`: run scheduled aggregator (e.g., `30s`, `1m`)
- `addfeed <name> <url>`: add feed (must be logged in)
- `feeds`: show all feeds
- `follow <feed_url>`: follow feed (must be logged in)
- `following`: list followed feeds
- `unfollow <feed_url>`: unfollow feed
- `browse [limit]`: show latest posts for current user

## Tips

- `go run .` is for development and fast iterations.
- `gator` (after `go install`) is the deployed CLI binary.
- Ensure Postgres is running and config points to correct `db_url`.

## GitHub

After coding, commit and push:
```bash
git add .
git commit -m "Add README and docs"
git push origin main
```

Then share your repo link (example):
`https://github.com/<your-github-username>/gator`
