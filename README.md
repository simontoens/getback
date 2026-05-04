# backup

A command-line tool to backup a directory tree from a source root to a destination root, delegating to `rsync` for file transfer.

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
go build -o backup cmd/backup/main.go
```

## Test

```
go test ./...
```

## Behavior

| Source  | Destination         | Action    |
|---------|---------------------|-----------|
| exists  | missing             | copy      |
| missing | exists              | delete    |
| exists  | exists same content | skip      |
| exists  | exists diff content | overwrite |

File comparison is byte-based using `rsync --checksum`. Size-based comparison would be faster (metadata only, no file reading) but is unreliable — two files can have the same size with different content.

