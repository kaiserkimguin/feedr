## feedr - Single Blog Feed Aggregator

A Go CLI tool that aggregates posts from a single blog feed, extracts clean text content, and exports posts as Markdown files for easy processing.

### Prerequisites

- Go (https://go.dev)
- PostgreSQL (https://www.postgresql.org)

### Installation

```bash
git clone <repo-url>
cd feedr
go mod tidy
go install .
```

### Setup

Create a PostgreSQL database and configure feedr:

```bash
echo '{
  "db_url": "postgres://user:pass@localhost:5432/feedr?sslmode=disable",
  "feed_url": "https://example.com/feed.xml",
  "interval": "30m"
}' > ~/.feedrconfig.json
```

The `interval` field is optional. When set, `agg` runs continuously and polls the feed at the specified interval. Supported values: `30s`, `5m`, `1h`, etc.

### Commands

| Command | Description |
|---------|-------------|
| `agg` | Fetch and store posts (continuous mode if `interval` is set in config) |
| `browse [n]` | Display the latest `n` posts (default: 10) |
| `export [n] [dir]` | Export the latest `n` posts as Markdown files to `dir` (default: current directory) |

### Data Model

Posts are stored with:
- Title and URL
- Clean text content (extracted from article HTML)
- Content hash (for deduplication)
- Published date
- Word count

### Markdown Export

Each post is exported as a separate `.md` file with:
```markdown
# Post Title

Published: 2024-01-15

---

[Post content text here...]

---

Source: https://example.com/post-url
```
