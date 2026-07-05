package rsyncparser

import "testing"

func TestParseStats(t *testing.T) {
	lines := []string{
		"",
		"Number of files: 1,234",
		"Number of files transferred: 42",
		"Total file size: 123,456 bytes",
	}
	s := ParseStats(lines)
	if s.TotalFiles != 1234 {
		t.Errorf("TotalFiles = %d, want 1234", s.TotalFiles)
	}
	if s.FilesTransferred != 42 {
		t.Errorf("FilesTransferred = %d, want 42", s.FilesTransferred)
	}
}

func TestParseStatsRegularFilesVariant(t *testing.T) {
	lines := []string{
		"Number of files: 10 (reg: 8, dir: 2)",
		"Number of regular files transferred: 3",
	}
	s := ParseStats(lines)
	if s.TotalFiles != 10 {
		t.Errorf("TotalFiles = %d, want 10", s.TotalFiles)
	}
	if s.FilesTransferred != 3 {
		t.Errorf("FilesTransferred = %d, want 3", s.FilesTransferred)
	}
}

func TestCollapseOrphans(t *testing.T) {
	cases := []struct {
		name  string
		input []string
		want  []string
	}{
		{
			name:  "dir collapses its contents",
			input: []string{"foo/", "foo/bar.txt", "foo/sub/", "foo/sub/qux.txt"},
			want:  []string{"foo/"},
		},
		{
			name:  "nested orphan dir collapses only its subtree",
			input: []string{"keep.txt", "foo/bar.txt", "foo/sub/", "foo/sub/qux.txt"},
			want:  []string{"keep.txt", "foo/bar.txt", "foo/sub/"},
		},
		{
			name:  "no dirs, no collapse",
			input: []string{"a.txt", "b.txt"},
			want:  []string{"a.txt", "b.txt"},
		},
		{
			name:  "empty",
			input: nil,
			want:  nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := CollapseOrphans(c.input)
			if len(got) != len(c.want) {
				t.Fatalf("got %v, want %v", got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Errorf("[%d] got %q want %q", i, got[i], c.want[i])
				}
			}
		})
	}
}

func TestFormatLine(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{">f+++++++++ subdir/file.txt", "COPY   subdir/file.txt"},
		{">f.st...... subdir/file.txt", "UPDATE subdir/file.txt"},
		{"*deleting   subdir/orphan.txt", "DELETE subdir/orphan.txt"},
		{"cd+++++++++ subdir/", ""},                         // directory, omit
		{"cL+++++++++ some/symlink", "COPY   some/symlink"}, // new symlink
		{"cL..T..... some/symlink", "UPDATE some/symlink"},  // retargeted symlink
		{".L...p.... some/symlink", ""},                     // attrs only, omit
		{".f          subdir/unchanged.txt", ""},            // no change, omit
		{"", ""},                                            // blank line, omit
	}
	for _, c := range cases {
		got := FormatLine(c.input)
		if got != c.want {
			t.Errorf("FormatLine(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}
