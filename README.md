# backup

A command-line tool to backup a directory tree from a source root to a destination root, delegating to `rsync` for file transfer.

## Behavior

| Source | Destination | Action |
|--------|-------------|--------|
| exists | missing | copy |
| missing | exists | delete |
| exists | exists, same bytes | skip |
| exists | exists, different bytes | overwrite |

File comparison is byte-based using `rsync --checksum`. Size-based comparison would be faster (metadata only, no file reading) but is unreliable — two files can have the same size with different content, causing a backup to silently skip a file that needs updating.

## Usage

```
backup [--dry-run] <src> <dst>
```

- `--dry-run`: show what would happen without making any changes

## Requirements

- Go 1.21+
- `rsync` installed and on `PATH`

## Build

```
go build -o backup .
```

## Test

```
go test ./...
```
