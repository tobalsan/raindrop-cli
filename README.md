# raindrop

CLI tool for consuming Raindrop.io bookmarks. Designed as a content inspiration source for AI agents.

## Install (dev symlink)

```bash
cd /Users/thinh/code/cli-tools/raindrop
make link   # builds + creates symlink to /usr/local/bin/raindrop
```

After code changes, rebuild:

```bash
make build  # symlink picks up changes automatically
```

## Auth

Get your test token from https://app.raindrop.io/settings/integrations

```bash
raindrop auth login --token <your-token>
```

## Usage

### List bookmarks

```bash
# List all bookmarks (newest first)
raindrop list

# List from specific collection
raindrop list -c 12345

# Search bookmarks
raindrop list -s "AI agents"

# Sort by different fields
raindrop list --sort -created    # newest first (default)
raindrop list --sort created     # oldest first
raindrop list --sort title       # alphabetical
raindrop list --sort score -s "query"  # by relevance (requires search)

# Pagination
raindrop list -n 20 --page 0     # 20 results, first page
```

### Get single bookmark

```bash
raindrop get 123456
```

### Collections

```bash
# List all collections
raindrop collection list

# Only root collections
raindrop collection list --root

# Only nested collections
raindrop collection list --children

# Get specific collection
raindrop collection get 12345
```

### User info

```bash
raindrop whoami
```

## Output formats

```bash
raindrop list                # table (default)
raindrop list -p             # plaintext
raindrop list -j             # JSON
```
