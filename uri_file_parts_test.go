package path

import "testing"

func TestPopulate_URIFileParts(t *testing.T) {
	tests := []struct {
		name, full                        string
		dir, file, fileBase, ext, extBase string
	}{
		{"README URI", "https://cyphr.me:8081/bob/joe.txt?name=ferret#nose?name=bob",
			"https://cyphr.me:8081/bob/", "joe.txt", "joe", ".txt", ".txt"},
		{"fragment only", "https://example.com/bob/joe.min.js#nose",
			"https://example.com/bob/", "joe.min.js", "joe", ".min.js", ".js"},
		{"no path, query only", "https://example.com?a=1",
			"https://", "example.com", "example", ".com", ".com"},
		{"no path, fragment only", "https://example.com#nose",
			"https://", "example.com", "example", ".com", ".com"},
		{"root path", "https://example.com/?a=1",
			"https://", "example.com", "example", ".com", ".com"},
		{"trailing slash", "https://example.com/dir/?a=1",
			"https://example.com/", "dir", "dir", "", ""},
		{"empty query", "https://example.com/a.txt?",
			"https://example.com/", "a.txt", "a", ".txt", ".txt"},
		{"slashes in query", "https://example.com/a/b.txt?next=https://x.test/y/z",
			"https://example.com/a/", "b.txt", "b", ".txt", ".txt"},
		{"encoded delimiters", "https://example.com/a%3Fb%23c.txt?x",
			"https://example.com/", "a%3Fb%23c.txt", "a%3Fb%23c", ".txt", ".txt"},
		{"opaque URI", "mailto:joe@example.com?subject=hi",
			"", "mailto:joe@example.com", "mailto:joe@example", ".com", ".com"},
		{"plain file path", "dir/file.txt?x#y",
			"dir/", "file.txt?x#y", "file", ".txt?x#y", ".txt?x#y"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Populated(tt.full)
			got := [5]string{p.Dir, p.File, p.FileBase, p.Ext, p.ExtBase}
			want := [5]string{tt.dir, tt.file, tt.fileBase, tt.ext, tt.extBase}
			if got != want {
				t.Errorf("%q: got (Dir, File, FileBase, Ext, ExtBase) %q, want %q", tt.full, got, want)
			}
		})
	}
}
