# raindrop CLI Specification

## Overview
CLI tool for consuming Raindrop.io bookmarks. Primary use case: content inspiration source for AI agents.

## API Reference
- **Base URL:** `https://api.raindrop.io/rest/v1`
- **Auth:** Bearer token (test token from https://app.raindrop.io/settings/integrations)
- **Rate limit:** 120 req/min

## Commands

### `raindrop auth login --token <token>`
Store test token in `~/.raindrop.yaml`

### `raindrop list`
List raindrops (bookmarks).

**Flags:**
- `--collection`, `-c` - Collection ID (0=all, -1=unsorted, -99=trash)
- `--search`, `-s` - Search query (supports Raindrop search operators)
- `--sort` - Sort order: `-created` (default), `created`, `title`, `-title`, `domain`, `-domain`, `score` (with search)
- `--limit`, `-n` - Results per page (max 50)
- `--page` - Page number (0-indexed)

**Example:**
```bash
raindrop list -c 12345 -s "AI agents" --sort -created -n 20
```

### `raindrop get <id>`
Get single raindrop by ID.

### `raindrop collection list`
List all collections.

**Flags:**
- `--root` - Only root collections (default: all)
- `--children` - Only nested collections

### `raindrop collection get <id>`
Get single collection by ID.

### `raindrop whoami`
Show authenticated user info.

## Output Formats
- Table (default)
- `--plaintext`, `-p` - Plain text
- `--json`, `-j` - JSON

## Project Structure
```
raindrop/
├── main.go
├── cmd/
│   ├── root.go
│   ├── auth.go
│   ├── list.go
│   ├── get.go
│   ├── collection.go
│   └── whoami.go
├── pkg/
│   ├── api/
│   │   └── client.go
│   ├── auth/
│   │   └── auth.go
│   └── output/
│       └── output.go
├── go.mod
└── README.md
```

## API Endpoints Used

### Raindrops
```
GET /rest/v1/raindrops/{collectionId}
  Query: search, sort, page, perpage

GET /rest/v1/raindrop/{id}
```

### Collections
```
GET /rest/v1/collections          # root collections
GET /rest/v1/collections/childrens # nested collections
GET /rest/v1/collection/{id}
```

### User
```
GET /rest/v1/user
```

## Raindrop Object (key fields)
```json
{
  "_id": 123,
  "title": "Article Title",
  "link": "https://example.com/article",
  "excerpt": "Description text",
  "domain": "example.com",
  "tags": ["ai", "agents"],
  "created": "2024-01-15T10:30:00Z",
  "collection": { "$id": 456 },
  "type": "article"
}
```

## Collection Object (key fields)
```json
{
  "_id": 456,
  "title": "AI Research",
  "count": 42,
  "parent": { "$id": 789 },
  "created": "2024-01-01T00:00:00Z"
}
```

## Reference Implementation
Follow patterns from `/Users/thinh/code/cli-tools/linctl`:
- Cobra for CLI framework
- Viper for config management
- Similar output formatting (table/plain/json)
