package backup

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const excludesFile = ".getbackexcludes"

type exclude struct {
	pattern  string
	noDelete bool // protect from deletion but still sync normally
}

var builtinExcludes = []exclude{
	{pattern: ".DS_Store"},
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

func RunBackup(src, dst string, dryRun bool, deleteOrphans bool, verbose bool, out io.Writer) error {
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
		if orphans, err = collectOrphans(src, dst, excludes); err != nil {
			return err
		}
	}

	cmd := exec.Command("rsync", buildArgs(src, dst, dryRun, deleteOrphans, excludes)...)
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
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		if line := formatLine(scanner.Text()); line != "" {
			fmt.Fprintln(out, line)
			hadOutput = true
		}
	}

	err = cmd.Wait()
	if stderrBuf.Len() > 0 {
		out.Write(stderrBuf.Bytes())
	}

	if verbose && len(orphans) > 0 {
		orphans = collapseOrphans(orphans)
		if hadOutput {
			fmt.Fprintln(out)
		}
		fmt.Fprintf(out, "Files in %s only:\n", dst)
		for _, p := range orphans {
			fmt.Fprintln(out, p)
		}
	}

	return err
}

func buildArgs(src, dst string, dryRun bool, deleteOrphans bool, excludes []exclude) []string {
	args := []string{
		"-a",                // archive: recursive, preserve permissions/owner/group/symlinks
		"--no-times",        // don't sync timestamps; comparison is byte-based, not mtime-based
		"--checksum",        // compare files by checksum, not size+mtime
		"--itemize-changes", // print a line for each changed file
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
func collectOrphans(src, dst string, excludes []exclude) ([]string, error) {
	args := buildArgs(src, dst, true, true, excludes)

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
		return nil, err
	}
	return orphans, nil
}

// collapseOrphans removes entries whose ancestor directory is also in the list,
// so that an orphaned directory is reported once rather than once per contained file.
func collapseOrphans(orphans []string) []string {
	dirs := make(map[string]bool)
	for _, p := range orphans {
		if strings.HasSuffix(p, "/") {
			dirs[p] = true
		}
	}
	var result []string
	for _, p := range orphans {
		if !underOrphanDir(p, dirs) {
			result = append(result, p)
		}
	}
	return result
}

func underOrphanDir(p string, dirs map[string]bool) bool {
	for i, c := range p {
		if i > 0 && c == '/' && i+1 < len(p) && dirs[p[:i+1]] {
			return true
		}
	}
	return false
}

// formatLine parses a single rsync --itemize-changes line and returns a
// human-readable "action  path" string, or "" if the line should be omitted.
//
// Itemize format: XYccccccc path
//
//	X: update type  > transfer to dst, * message (e.g. "deleting"), . no update, c local change
//	Y: file type    f file, d directory, L symlink
func formatLine(line string) string {
	// rsync sometimes emits non-itemize lines (e.g. blank, summary)
	spaceIdx := strings.Index(line, " ")
	if spaceIdx < 2 || (line[0] != '*' && line[1] == 'd') {
		return "" // skip directories and non-itemize lines
	}

	code := line[:spaceIdx]
	path := strings.TrimPrefix(strings.TrimLeft(line[spaceIdx+1:], " "), "./")
	if path == "" {
		return ""
	}

	switch {
	case code[0] == '*' && strings.HasPrefix(code[1:], "deleting"):
		return fmt.Sprintf("DELETE %s", path)
	case code[1] == 'f' && strings.Contains(code[2:], "+"):
		return fmt.Sprintf("COPY   %s", path)
	case code[1] == 'f' && code[0] == '>':
		return fmt.Sprintf("UPDATE %s", path)
	case code[0] == '.' && code[1] == 'f':
		return ""
	default:
		return fmt.Sprintf("RSYNC  %s", line)
	}
}
