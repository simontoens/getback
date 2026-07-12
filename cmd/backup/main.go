package main

import (
	"flag"
	"fmt"
	"os"

	"backup/internal/backup"
)

func main() {
	src := flag.String("source", "", "source directory to back up (required)")
	dst := flag.String("dest", "", "destination directory to back up to (required)")
	dryRun := flag.Bool("dry-run", false, "show what would happen without making changes")
	deleteOrphans := flag.Bool("delete", false, "delete files in dst that don't exist in src (default: warn only)")
	noChecksum := flag.Bool("no-checksum", false, "skip checksum comparison; assume a file is unchanged if it exists at both source and dest")
	verbose := flag.Bool("verbose", false, "print files in dst that don't exist in src")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: backup --source=<path> --dest=<path> [--dry-run] [--delete] [--no-checksum] [--verbose]")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *src == "" || *dst == "" {
		flag.Usage()
		os.Exit(1)
	}
	if err := backup.RunBackup(*src, *dst, *dryRun, *deleteOrphans, *noChecksum, *verbose, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
