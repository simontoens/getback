package backup

import (
	"io"
	"os/exec"
)

func RunBackup(src, dst string, dryRun bool, out io.Writer) error {
	args := []string{"-a", "--no-times", "--checksum", "--delete", "--itemize-changes", src + "/", dst + "/"}
	if dryRun {
		args = append([]string{"--dry-run"}, args...)
	}
	cmd := exec.Command("rsync", args...)
	cmd.Stdout = out
	cmd.Stderr = out
	return cmd.Run()
}
