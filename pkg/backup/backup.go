package backup

import (
	"io"
	"os/exec"
)

func RunBackup(src, dst string, dryRun bool, out io.Writer) error {
	args := []string{
		"-a",                // archive: recursive, preserve permissions/owner/group/symlinks
		"--no-times",        // don't sync timestamps; comparison is byte-based, not mtime-based
		"--checksum",        // compare files by checksum, not size+mtime
		"--delete",          // delete dst files that no longer exist in src
		"--itemize-changes", // print a line for each changed file
		src + "/",           // trailing slash: sync contents of src, not src itself
		dst + "/",
	}
	if dryRun {
		args = append([]string{"--dry-run"}, args...)
	}
	cmd := exec.Command("rsync", args...)
	cmd.Stdout = out
	cmd.Stderr = out
	return cmd.Run()
}
