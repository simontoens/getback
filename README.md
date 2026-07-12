# backup

A command-line tool to backup a directory tree from a source root to a destination root, delegating to `rsync` for file transfer.

## Usage

```
backup --source=<path> --dest=<path> [--dry-run] [--delete] [--no-checksum] [--verbose]
```

| Flag | Description |
|------|-------------|
| `--source=<path>` | Source directory to back up (required) |
| `--dest=<path>` | Destination directory to back up to (required) |
| `--dry-run` | Show what would happen without making any changes |
| `--delete` | Delete files in dest that don't exist in source (default: leave them, report with `--verbose`) |
| `--no-checksum` | Skip checksum comparison; if a file exists at the same path in both source and dest, assume it's unchanged and don't compare or transfer it |
| `--verbose` | Print files found in dest that don't exist in source |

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

| Source  | Destination         | Output              |
|---------|---------------------|---------------------|
| exists  | missing             | `COPY   <path>`     |
| missing | exists              | listed under "Files in \<dest\> only" with `--verbose`; deleted with `--delete` |
| exists  | exists same content | (no output)         |
| exists  | exists diff content | `UPDATE <path>`     |

When `--delete` is set, files removed from dest are shown as `DELETE <path>`.

File comparison is byte-based using `rsync --checksum`. Size-based comparison would be faster (metadata only, no file reading) but is unreliable — two files can have the same size with different content.

With `--no-checksum`, comparison is skipped entirely: any file that already exists at the same path in dest is left alone, even if its content differs from source. This trades correctness for speed on large trees where most files are known to be unchanged.

## Exclude patterns

Place a `.getbackexcludes` file in the source directory to control which paths are excluded from the backup. Each line is an rsync glob pattern; blank lines and lines starting with `#` are ignored.

```
# example .getbackexcludes
*.log
tmp/
secret.txt
cache/ NODELETE
```

Append `NODELETE` to a pattern to protect matching files from deletion in dst (when using `--delete`) while still copying them from src if they exist there. Without `NODELETE`, matching files are skipped entirely — not copied from src and not deleted from dst.

`.DS_Store` files are always excluded regardless of whether a `.getbackexcludes` file exists.

