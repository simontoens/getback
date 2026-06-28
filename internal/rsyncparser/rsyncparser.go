package rsyncparser

import (
	"fmt"
	"strconv"
	"strings"
)

type Stats struct {
	TotalFiles       int
	FilesTransferred int
}

// ParseStats extracts file counts from rsync --stats output lines.
func ParseStats(lines []string) Stats {
	var s Stats
	for _, line := range lines {
		if strings.HasPrefix(line, "Number of files:") {
			s.TotalFiles = parseStatInt(line)
		} else if strings.HasPrefix(line, "Number of files transferred:") ||
			strings.HasPrefix(line, "Number of regular files transferred:") {
			s.FilesTransferred = parseStatInt(line)
		}
	}
	return s
}

func parseStatInt(line string) int {
	// value is after the colon, may be followed by extra info in parens
	colon := strings.Index(line, ":")
	if colon < 0 {
		return 0
	}
	field := strings.TrimSpace(line[colon+1:])
	field = strings.ReplaceAll(field, ",", "")
	if paren := strings.Index(field, " "); paren >= 0 {
		field = field[:paren]
	}
	n, _ := strconv.Atoi(field)
	return n
}

// FormatLine parses a single rsync --itemize-changes line and returns a
// human-readable "action  path" string, or "" if the line should be omitted.
//
// Itemize format: XYccccccc path
//
//	X: update type  > transfer to dst, * message (e.g. "deleting"), . no update, c local change
//	Y: file type    f file, d directory, L symlink
func FormatLine(line string) string {
	// rsync sometimes emits non-itemize lines (e.g. blank, stats)
	if len(line) == 0 || !strings.ContainsRune("<>ch.*", rune(line[0])) {
		return ""
	}
	spaceIdx := strings.Index(line, " ")
	if spaceIdx < 2 || (line[0] != '*' && line[1] == 'd') {
		return "" // skip directories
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

// CollapseOrphans removes entries whose ancestor directory is also in the list,
// so that an orphaned directory is reported once rather than once per contained file.
func CollapseOrphans(orphans []string) []string {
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
