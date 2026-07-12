package backup

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFileOnlyInSource(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	files := map[string]string{
		"subdir/file.txt":        "hello backup",
		"subdir/nested/data.txt": "nested content",
		"other/notes.txt":        "some notes",
	}
	for rel, content := range files {
		writeFile(src, rel, content)
	}

	if err := RunBackup(src, dst, false, false, false, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	for rel, want := range files {
		got := readFile(dst, rel)
		if got != want {
			t.Errorf("%s: got %q want %q", rel, got, want)
		}
	}
}

func TestFilesSameBytesDestOlderMtime(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "file.txt", "same content")
	writeFile(dst, "file.txt", "same content")

	dstPath := filepath.Join(dst, "file.txt")
	srcPath := filepath.Join(src, "file.txt")

	older := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(dstPath, older, older); err != nil {
		panic(err)
	}
	newer := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(srcPath, newer, newer); err != nil {
		panic(err)
	}

	if err := RunBackup(src, dst, false, false, false, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	info, err := os.Stat(dstPath)
	if err != nil {
		panic(err)
	}
	if !info.ModTime().Equal(older) {
		t.Errorf("expected dst file to be untouched but mtime changed")
	}
}

func TestFilesSameBytesDestNewerMtime(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "file.txt", "same content")
	writeFile(dst, "file.txt", "same content")

	dstPath := filepath.Join(dst, "file.txt")
	srcPath := filepath.Join(src, "file.txt")

	older := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(srcPath, older, older); err != nil {
		panic(err)
	}
	newer := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(dstPath, newer, newer); err != nil {
		panic(err)
	}

	if err := RunBackup(src, dst, false, false, false, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	info, err := os.Stat(dstPath)
	if err != nil {
		panic(err)
	}
	if !info.ModTime().Equal(newer) {
		t.Errorf("expected dst file to be untouched but mtime changed")
	}
}

func TestFileContentSame(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "subdir/file.txt", "same content")
	writeFile(dst, "subdir/file.txt", "same content")

	dstPath := filepath.Join(dst, "subdir/file.txt")
	info, err := os.Stat(dstPath)
	if err != nil {
		panic(err)
	}
	mtimeBefore := info.ModTime()

	if err := RunBackup(src, dst, false, false, false, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	info, err = os.Stat(dstPath)
	if err != nil {
		panic(err)
	}
	if !info.ModTime().Equal(mtimeBefore) {
		t.Errorf("expected dst file to be untouched but mtime changed")
	}
}

func TestFileContentDiffers(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "subdir/file.txt", "source content")
	writeFile(dst, "subdir/file.txt", "old dest content")

	if err := RunBackup(src, dst, false, false, false, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	got := readFile(dst, "subdir/file.txt")
	if got != "source content" {
		t.Errorf("content mismatch: got %q want %q", got, "source content")
	}
}

func TestNoChecksumSkipsExistingFileEvenIfContentDiffers(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "subdir/file.txt", "source content")
	writeFile(dst, "subdir/file.txt", "old dest content")

	if err := RunBackup(src, dst, false, false, true, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	got := readFile(dst, "subdir/file.txt")
	if got != "old dest content" {
		t.Errorf("expected dst file to be left untouched with --no-checksum, got %q", got)
	}
}

func TestNoChecksumStillCopiesNewFile(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "subdir/file.txt", "hello backup")

	if err := RunBackup(src, dst, false, false, true, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	got := readFile(dst, "subdir/file.txt")
	if got != "hello backup" {
		t.Errorf("expected file only in src to still be copied, got %q", got)
	}
}

func TestFileOnlyInDest(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(dst, "subdir/orphan.txt", "i should survive")

	var out bytes.Buffer
	if err := RunBackup(src, dst, false, false, false, true, &out); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	_, err := os.Stat(filepath.Join(dst, "subdir/orphan.txt"))
	if os.IsNotExist(err) {
		t.Errorf("expected subdir/orphan.txt to be kept in dst (deleteOrphans=false)")
	}

	if !strings.Contains(out.String(), "Files in") || !strings.Contains(out.String(), "subdir/") {
		t.Errorf("expected verbose output about subdir/, got: %s", out.String())
	}
}

func TestCollectOrphansErrorIncludesStderr(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	// An unreadable dst subdirectory makes rsync's orphan-scan dry-run
	// (triggered by verbose && !deleteOrphans) fail with a permission error.
	locked := filepath.Join(dst, "locked")
	if err := os.Mkdir(locked, 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(dst, "locked/file.txt", "unreadable")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0755) })

	err := RunBackup(src, dst, false, false, false, true, io.Discard)
	if err == nil {
		t.Fatal("expected RunBackup to fail due to unreadable dst subdirectory")
	}
	if !strings.Contains(err.Error(), "rsync") {
		t.Errorf("expected error to include rsync's stderr output, got: %v", err)
	}
}

func TestFileOnlyInDestDeleteOrphans(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(dst, "subdir/orphan.txt", "i should be deleted")

	if err := RunBackup(src, dst, false, true, false, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	_, err := os.Stat(filepath.Join(dst, "subdir/orphan.txt"))
	if !os.IsNotExist(err) {
		t.Errorf("expected subdir/orphan.txt to be deleted from dst (deleteOrphans=true)")
	}
}

func TestDryRunFileOnlyInSource(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "subdir/file.txt", "hello backup")

	var out bytes.Buffer
	if err := RunBackup(src, dst, true, false, false, false, &out); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	_, err := os.Stat(filepath.Join(dst, "subdir/file.txt"))
	if !os.IsNotExist(err) {
		t.Errorf("dry-run should not have copied file to dst")
	}

	if !strings.Contains(out.String(), "COPY   subdir/file.txt") {
		t.Errorf("expected output to contain 'copy    subdir/file.txt', got: %s", out.String())
	}
}

func TestDryRunFileOnlyInDest(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(dst, "subdir/orphan.txt", "i should not be deleted")

	var out bytes.Buffer
	if err := RunBackup(src, dst, true, false, false, true, &out); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	_, err := os.Stat(filepath.Join(dst, "subdir/orphan.txt"))
	if os.IsNotExist(err) {
		t.Errorf("dry-run should not have deleted file from dst")
	}

	if !strings.Contains(out.String(), "Files in") || !strings.Contains(out.String(), "subdir/") {
		t.Errorf("expected verbose output about subdir/, got: %s", out.String())
	}
}

func TestDryRunFileOnlyInDestDeleteOrphans(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(dst, "subdir/orphan.txt", "i should not be deleted")

	var out bytes.Buffer
	if err := RunBackup(src, dst, true, true, false, false, &out); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	_, err := os.Stat(filepath.Join(dst, "subdir/orphan.txt"))
	if os.IsNotExist(err) {
		t.Errorf("dry-run should not have deleted file from dst")
	}

	if !strings.Contains(out.String(), "DELETE subdir/orphan.txt") {
		t.Errorf("expected dry-run to show 'delete  subdir/orphan.txt', got: %s", out.String())
	}
}

func TestDryRunFileContentDiffers(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "subdir/file.txt", "source content")
	writeFile(dst, "subdir/file.txt", "old dest content")

	var out bytes.Buffer
	if err := RunBackup(src, dst, true, false, false, false, &out); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	got := readFile(dst, "subdir/file.txt")
	if got != "old dest content" {
		t.Errorf("dry-run should not have overwritten dst file, got: %q", got)
	}

	if !strings.Contains(out.String(), "UPDATE subdir/file.txt") {
		t.Errorf("expected output to contain 'update  subdir/file.txt', got: %s", out.String())
	}
}

func TestExcludePatterns(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "file.txt", "keep me")
	writeFile(src, ".DS_Store", "ignore me")
	writeFile(src, "subdir/.DS_Store", "ignore me too")

	if err := RunBackup(src, dst, false, false, false, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	if readFile(dst, "file.txt") != "keep me" {
		t.Errorf("expected file.txt to be copied")
	}

	for _, p := range []string{".DS_Store", "subdir/.DS_Store"} {
		_, err := os.Stat(filepath.Join(dst, p))
		if !os.IsNotExist(err) {
			t.Errorf("expected %s to be excluded from dst", p)
		}
	}
}

func TestExcludeFilePatterns(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "keep.txt", "keep me")
	writeFile(src, "skip.log", "ignore me")
	writeFile(src, "subdir/skip.log", "ignore me too")
	writeFile(src, excludesFile, "*.log\n# this is a comment\n")

	if err := RunBackup(src, dst, false, false, false, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	if readFile(dst, "keep.txt") != "keep me" {
		t.Errorf("expected keep.txt to be copied")
	}
	for _, p := range []string{"skip.log", "subdir/skip.log"} {
		_, err := os.Stat(filepath.Join(dst, p))
		if !os.IsNotExist(err) {
			t.Errorf("expected %s to be excluded from dst", p)
		}
	}
}

func TestNoDeleteExclude(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(dst, "protected.txt", "keep me")
	writeFile(src, excludesFile, "protected.txt NODELETE\n")

	if err := RunBackup(src, dst, false, true, false, false, io.Discard); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	got := readFile(dst, "protected.txt")
	if got != "keep me" {
		t.Errorf("expected protected.txt to survive --delete, got %q", got)
	}
}

func TestVerboseStatsNoLeadingNewlineWhenNoOutput(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "file.txt", "same content")
	writeFile(dst, "file.txt", "same content")

	var out bytes.Buffer
	if err := RunBackup(src, dst, false, false, false, true, &out); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	if strings.HasPrefix(out.String(), "\n") {
		t.Errorf("output should not start with a newline when there is no copy/update/delete output, got: %q", out.String())
	}
}

func TestVerboseStatsLeadingNewlineWhenOutput(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeFile(src, "file.txt", "new content")

	var out bytes.Buffer
	if err := RunBackup(src, dst, false, false, false, true, &out); err != nil {
		t.Fatalf("RunBackup failed: %v", err)
	}

	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	// stats line should be preceded by a blank line
	for i, line := range lines {
		if strings.Contains(line, "files scanned") && i > 0 && lines[i-1] != "" {
			t.Errorf("expected blank line before stats, got %q before %q", lines[i-1], line)
		}
	}
}

func TestLoadExcludes(t *testing.T) {
	src := t.TempDir()
	writeFile(src, excludesFile, "*.log\ntmp/ NODELETE\n# comment\n\nplain.txt\n")

	excludes, err := loadExcludes(src)
	if err != nil {
		t.Fatalf("loadExcludes failed: %v", err)
	}

	want := []exclude{
		{pattern: "*.log", noDelete: false},
		{pattern: "tmp/", noDelete: true},
		{pattern: "plain.txt", noDelete: false},
	}
	if len(excludes) != len(want) {
		t.Fatalf("got %d excludes, want %d: %+v", len(excludes), len(want), excludes)
	}
	for i, e := range excludes {
		if e != want[i] {
			t.Errorf("exclude[%d] = %+v, want %+v", i, e, want[i])
		}
	}
}

func TestBuildArgs(t *testing.T) {
	cases := []struct {
		src, dst      string
		dryRun        bool
		deleteOrphans bool
		noChecksum    bool
		wantSrc       string
		wantDst       string
		wantFlags     []string
		wantAbsent    []string
	}{
		{
			src: "/src", dst: "/dst",
			wantSrc: "/src/", wantDst: "/dst/",
			wantFlags:  []string{"-a", "--checksum", "--itemize-changes"},
			wantAbsent: []string{"--dry-run", "--delete", "--ignore-existing"},
		},
		{
			src: "/src/", dst: "/dst/", // already have trailing slash
			wantSrc: "/src/", wantDst: "/dst/",
		},
		{
			src: "/src", dst: "/dst", dryRun: true,
			wantFlags: []string{"--dry-run"},
		},
		{
			src: "/src", dst: "/dst", deleteOrphans: true,
			wantFlags:  []string{"--delete"},
			wantAbsent: []string{"--dry-run"},
		},
		{
			src: "/src", dst: "/dst", dryRun: true, deleteOrphans: true,
			wantFlags: []string{"--dry-run", "--delete"},
		},
		{
			src: "/src", dst: "/dst", noChecksum: true,
			wantFlags:  []string{"--ignore-existing"},
			wantAbsent: []string{"--checksum"},
		},
	}

	for _, c := range cases {
		args := buildArgs(c.src, c.dst, c.dryRun, c.deleteOrphans, c.noChecksum, builtinExcludes)

		// last two args are always src and dst
		gotSrc, gotDst := args[len(args)-2], args[len(args)-1]
		if c.wantSrc != "" && gotSrc != c.wantSrc {
			t.Errorf("buildArgs(%q, %q, ...) src = %q, want %q", c.src, c.dst, gotSrc, c.wantSrc)
		}
		if c.wantDst != "" && gotDst != c.wantDst {
			t.Errorf("buildArgs(%q, %q, ...) dst = %q, want %q", c.src, c.dst, gotDst, c.wantDst)
		}

		contains := func(flag string) bool {
			for _, a := range args {
				if a == flag {
					return true
				}
			}
			return false
		}
		for _, flag := range c.wantFlags {
			if !contains(flag) {
				t.Errorf("buildArgs(%q, %q, dryRun=%v, deleteOrphans=%v): missing %q in %v", c.src, c.dst, c.dryRun, c.deleteOrphans, flag, args)
			}
		}
		for _, flag := range c.wantAbsent {
			if contains(flag) {
				t.Errorf("buildArgs(%q, %q, dryRun=%v, deleteOrphans=%v): unexpected %q in %v", c.src, c.dst, c.dryRun, c.deleteOrphans, flag, args)
			}
		}
	}
}

func writeFile(root, rel, content string) {
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		panic(err)
	}
}

func readFile(root, rel string) string {
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		panic(err)
	}
	return string(b)
}
