package backup

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"backup/internal/fileutils"
	"backup/internal/rsyncparser"
)

const excludesFile = ".getbackexcludes"

type exclude struct {
	pattern  string
	noDelete bool // protect from deletion but still sync normally
}

var builtinExcludes = []exclude{
	{pattern: ".DS_Store"},
}

func RunBackup(src, dst string, dryRun bool, deleteOrphans bool, noChecksum bool, verbose bool, out io.Writer) error {
	if err := validate(src, dst); err != nil {
		return err
	}

	extraExcludes, err := loadExcludes(src)
	if err != nil {
		return err
	}
	excludes := append(builtinExcludes, extraExcludes...)

	if verbose {
		fmt.Fprintln(out, "Excluding:")
		for _, e := range excludes {
			if e.noDelete {
				fmt.Fprintf(out, "  %s (NODELETE)\n", e.pattern)
			} else {
				fmt.Fprintf(out, "  %s\n", e.pattern)
			}
		}
		fmt.Fprintln(out)
	}

	var orphans []string
	if verbose && !deleteOrphans {
		if orphans, err = collectOrphans(src, dst, excludes, noChecksum); err != nil {
			return err
		}
	}

	cmd := exec.Command("rsync", buildArgs(src, dst, dryRun, deleteOrphans, noChecksum, excludes)...)
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	hadOutput := false
	var allLines []string
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		allLines = append(allLines, line)
		if formatted := rsyncparser.FormatLine(line); formatted != "" {
			fmt.Fprintln(out, formatted)
			hadOutput = true
		}
	}

	err = cmd.Wait()
	if stderrBuf.Len() > 0 {
		out.Write(stderrBuf.Bytes())
	}

	if verbose {
		stats := rsyncparser.ParseStats(allLines)
		if hadOutput {
			fmt.Fprintln(out)
		}
		fmt.Fprintf(out, "%d files scanned, %d transferred\n", stats.TotalFiles, stats.FilesTransferred)
	}

	if verbose && len(orphans) > 0 {
		orphans = rsyncparser.CollapseOrphans(orphans)
		if hadOutput {
			// add a new line for this section
			fmt.Fprintln(out)
		}
		fmt.Fprintf(out, "Files in %s only:\n", dst)
		slices.Sort(orphans)
		for _, p := range orphans {
			fmt.Fprintln(out, p)
		}
	}

	return err
}

func validate(src, dst string) error {
	if err := validateDir(src, "source"); err != nil {
		return err
	}
	return validateDir(dst, "destination")
}

func validateDir(path, label string) error {
	if !fileutils.FileExists(path) {
		return fmt.Errorf("%s does not exist: %s", label, path)
	}
	if !fileutils.IsDirectory(path) {
		return fmt.Errorf("%s is not a directory: %s", label, path)
	}
	return nil
}

func loadExcludes(src string) ([]exclude, error) {
	path := filepath.Join(src, excludesFile)
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var excludes []exclude
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		e := exclude{}
		if rest, found := strings.CutSuffix(line, " NODELETE"); found {
			e.pattern = strings.TrimSpace(rest)
			e.noDelete = true
		} else {
			e.pattern = line
		}
		excludes = append(excludes, e)
	}
	return excludes, scanner.Err()
}

func buildArgs(src, dst string, dryRun bool, deleteOrphans bool, noChecksum bool, excludes []exclude) []string {
	args := []string{
		"-a",                // archive: recursive, preserve permissions/owner/group/symlinks
		"--no-times",        // don't sync timestamps; comparison is byte-based, not mtime-based
		"--itemize-changes", // print a line for each changed file
		"--stats",           // print file count summary
	}
	if noChecksum {
		args = append(args, "--ignore-existing") // skip any path that exists at dst, without comparing content
	} else {
		args = append(args, "--checksum") // compare files by checksum, not size+mtime
	}
	if deleteOrphans {
		args = append(args, "--delete")
	}
	for _, e := range excludes {
		if e.noDelete {
			args = append(args, "--filter=protect "+e.pattern)
		} else {
			args = append(args, "--exclude="+e.pattern)
		}
	}
	args = append(args,
		strings.TrimRight(src, "/")+"/",
		strings.TrimRight(dst, "/")+"/",
	)
	if dryRun {
		args = append([]string{"--dry-run"}, args...)
	}
	return args
}

// collectOrphans does a dry-run with --delete to detect files in dst that are
// absent from src, and returns their paths without deleting anything.
func collectOrphans(src, dst string, excludes []exclude, noChecksum bool) ([]string, error) {
	args := buildArgs(src, dst, true, true, noChecksum, excludes)

	cmd := exec.Command("rsync", args...)
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	var orphans []string
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "*deleting") {
			spaceIdx := strings.Index(line, " ")
			orphans = append(orphans, strings.TrimLeft(line[spaceIdx+1:], " "))
		}
	}


	if err := cmd.Wait(); err != nil {
		if stderrBuf.Len() > 0 {
			return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(stderrBuf.String()))
		}
		return nil, err
	}
	return orphans, nil
}

