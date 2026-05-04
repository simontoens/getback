package main

import (
	"flag"
	"fmt"
	"os"

	"backup/internal/backup"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "show what would happen without making changes")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: backup [--dry-run] <src> <dst>")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(1)
	}

	src, dst := flag.Arg(0), flag.Arg(1)
	if err := backup.RunBackup(src, dst, *dryRun, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
