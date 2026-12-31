package path

import "testing"

func TestNormalize(t *testing.T) {
	cases := []struct{ in, want string }{
		{`C:\a\b.txt`, `C:/a/b.txt`},
		{`c:/a\b.txt`, `c:/a/b.txt`},
		{`\\server\share\file.txt`, `//server/share/file.txt`},
		{`C:\`, `C:/`},
		{``, ``},
		{`a\b.txt`, `a\b.txt`},
		{`\dir\file.txt`, `\dir\file.txt`},
		{`C:a\b.txt`, `C:a\b.txt`},
		{`\\server`, `\\server`},
		{`/unix/a\b.txt`, `/unix/a\b.txt`},
		{`https://example.com/a\b?x=C:\y`, `https://example.com/a\b?x=C:\y`},
		{`file:///C:\a\b.txt`, `file:///C:\a\b.txt`},
	}
	for _, c := range cases {
		if got := Normalize(c.in); got != c.want {
			t.Errorf("Normalize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
