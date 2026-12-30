package path

import "testing"

func TestPopulate_URIFileParts(t *testing.T) {
	tests := []PathParts{
		// README URI
		{
			Full: "https://cyphr.me:8081/bob/joe.txt?name=ferret#nose?name=bob",
			Dir:  "https://cyphr.me:8081/bob/", File: "joe.txt", FileBase: "joe", Ext: ".txt", ExtBase: ".txt",
			Origin: "https://cyphr.me:8081", PostOrigin: "/bob/joe.txt?name=ferret#nose?name=bob",
			URIBase: "https://cyphr.me:8081/bob/joe.txt",
			Scheme:  "https", Authority: "cyphr.me:8081", Host: "cyphr.me", Port: ":8081", URIPath: "/bob/joe.txt",
			Query: "name=ferret", Fragment: "nose?name=bob", Anchor: "nose", FragmentQuery: "name=bob",
			Quag: "?name=ferret#nose?name=bob",
		},
		// fragment only
		{
			Full: "https://example.com/bob/joe.min.js#nose",
			Dir:  "https://example.com/bob/", File: "joe.min.js", FileBase: "joe", Ext: ".min.js", ExtBase: ".js",
			Origin: "https://example.com", PostOrigin: "/bob/joe.min.js#nose", URIBase: "https://example.com/bob/joe.min.js",
			Scheme: "https", Authority: "example.com", Host: "example.com", URIPath: "/bob/joe.min.js",
			Fragment: "nose", Anchor: "nose", Quag: "#nose",
		},
		// no path, query only
		{
			Full: "https://example.com?a=1",
			Dir:  "https://", File: "example.com", FileBase: "example", Ext: ".com", ExtBase: ".com",
			Origin: "https://example.com", PostOrigin: "?a=1", URIBase: "https://example.com",
			Scheme: "https", Authority: "example.com", Host: "example.com",
			Query: "a=1", Quag: "?a=1",
		},
		// no path, fragment only
		{
			Full: "https://example.com#nose",
			Dir:  "https://", File: "example.com", FileBase: "example", Ext: ".com", ExtBase: ".com",
			Origin: "https://example.com", PostOrigin: "#nose", URIBase: "https://example.com",
			Scheme: "https", Authority: "example.com", Host: "example.com",
			Fragment: "nose", Anchor: "nose", Quag: "#nose",
		},
		// root path
		{
			Full: "https://example.com/?a=1",
			Dir:  "https://", File: "example.com", FileBase: "example", Ext: ".com", ExtBase: ".com",
			Origin: "https://example.com", PostOrigin: "?a=1", URIBase: "https://example.com",
			Scheme: "https", Authority: "example.com", Host: "example.com",
			Query: "a=1", Quag: "?a=1",
		},
		// trailing slash
		{
			Full: "https://example.com/dir/?a=1",
			Dir:  "https://example.com/", File: "dir", FileBase: "dir",
			Origin: "https://example.com", PostOrigin: "/dir/?a=1", URIBase: "https://example.com/dir/",
			Scheme: "https", Authority: "example.com", Host: "example.com", URIPath: "/dir/",
			Query: "a=1", Quag: "?a=1",
		},
		// empty query
		{
			Full: "https://example.com/a.txt?",
			Dir:  "https://example.com/", File: "a.txt", FileBase: "a", Ext: ".txt", ExtBase: ".txt",
			Origin: "https://example.com", PostOrigin: "/a.txt", URIBase: "https://example.com/a.txt",
			Scheme: "https", Authority: "example.com", Host: "example.com", URIPath: "/a.txt",
		},
		// slashes in query
		{
			Full: "https://example.com/a/b.txt?next=https://x.test/y/z",
			Dir:  "https://example.com/a/", File: "b.txt", FileBase: "b", Ext: ".txt", ExtBase: ".txt",
			Origin: "https://example.com", PostOrigin: "/a/b.txt?next=https://x.test/y/z", URIBase: "https://example.com/a/b.txt",
			Scheme: "https", Authority: "example.com", Host: "example.com", URIPath: "/a/b.txt",
			Query: "next=https://x.test/y/z", Quag: "?next=https://x.test/y/z",
		},
		// encoded delimiters
		{
			Full: "https://example.com/a%3Fb%23c.txt?x",
			Dir:  "https://example.com/", File: "a%3Fb%23c.txt", FileBase: "a%3Fb%23c", Ext: ".txt", ExtBase: ".txt",
			Origin: "https://example.com", PostOrigin: "/a?b#c.txt?x", URIBase: "https://example.com/a?b#c.txt",
			Scheme: "https", Authority: "example.com", Host: "example.com", URIPath: "/a?b#c.txt",
			Query: "x", Quag: "?x",
		},
		// opaque URI
		{
			Full: "mailto:joe@example.com?subject=hi",
			File: "mailto:joe@example.com", FileBase: "mailto:joe@example", Ext: ".com", ExtBase: ".com",
			Scheme: "mailto",
			Query:  "subject=hi", Quag: "?subject=hi",
		},
		// plain file path
		{
			Full: "dir/file.txt?x#y",
			Dir:  "dir/", File: "file.txt?x#y", FileBase: "file", Ext: ".txt?x#y", ExtBase: ".txt?x#y",
		},
	}
	for _, want := range tests {
		t.Run(want.Full, func(t *testing.T) {
			if got := *Populated(want.Full); got != want {
				t.Errorf("got  %+v\nwant %+v", got, want)
			}
		})
	}
}
