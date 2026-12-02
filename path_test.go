package path

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func ExamplePopulated_file() {
	paths := []string{
		"",
		"/",
		"app",
		"/app",
		"app.js",
		"app.min.js",
		"e/app.min.js",
		"/a/e/app.min.js",
		"../a/e/app.min.js",
	}

	for _, v := range paths {
		p := Populated(v)
		PrintPretty(p)
	}

	// Output:
	// {
	//     "full": ""
	// }
	// {
	//     "full": "/"
	// }
	// {
	//     "full": "app",
	//     "file": "app",
	//     "file_base": "app"
	// }
	// {
	//     "full": "/app",
	//     "dir": "/",
	//     "file": "app",
	//     "file_base": "app"
	// }
	// {
	//     "full": "app.js",
	//     "file": "app.js",
	//     "file_base": "app",
	//     "ext": ".js",
	//     "ext_base": ".js"
	// }
	// {
	//     "full": "app.min.js",
	//     "file": "app.min.js",
	//     "file_base": "app",
	//     "ext": ".min.js",
	//     "ext_base": ".js"
	// }
	// {
	//     "full": "e/app.min.js",
	//     "dir": "e/",
	//     "file": "app.min.js",
	//     "file_base": "app",
	//     "ext": ".min.js",
	//     "ext_base": ".js"
	// }
	// {
	//     "full": "/a/e/app.min.js",
	//     "dir": "/a/e/",
	//     "file": "app.min.js",
	//     "file_base": "app",
	//     "ext": ".min.js",
	//     "ext_base": ".js"
	// }
	// {
	//     "full": "../a/e/app.min.js",
	//     "dir": "../a/e/",
	//     "file": "app.min.js",
	//     "file_base": "app",
	//     "ext": ".min.js",
	//     "ext_base": ".js"
	// }
}

func ExamplePopulated_uri() {
	paths := []string{
		"",
		"https://cyphr.me/coze",
		"https://cyphr.me/assets/img/cyphrme_long.png",
		"https://localhost:8081/",
		"https://localhost:8081",
		"sftp://example.com/joe/bob/file.txt",
	}

	for _, v := range paths {
		p := Populated(v)
		//fmt.Println(p)
		PrintPretty(p)
	}

	// Output:
	// {
	//     "full": ""
	// }
	// {
	//     "full": "https://cyphr.me/coze",
	//     "dir": "https://cyphr.me/",
	//     "file": "coze",
	//     "file_base": "coze",
	//     "origin": "https://cyphr.me",
	//     "post_origin": "/coze",
	//     "uri_base": "https://cyphr.me/coze",
	//     "scheme": "https",
	//     "authority": "cyphr.me",
	//     "host": "cyphr.me",
	//     "uri_path": "/coze"
	// }
	// {
	//     "full": "https://cyphr.me/assets/img/cyphrme_long.png",
	//     "dir": "https://cyphr.me/assets/img/",
	//     "file": "cyphrme_long.png",
	//     "file_base": "cyphrme_long",
	//     "ext": ".png",
	//     "ext_base": ".png",
	//     "origin": "https://cyphr.me",
	//     "post_origin": "/assets/img/cyphrme_long.png",
	//     "uri_base": "https://cyphr.me/assets/img/cyphrme_long.png",
	//     "scheme": "https",
	//     "authority": "cyphr.me",
	//     "host": "cyphr.me",
	//     "uri_path": "/assets/img/cyphrme_long.png"
	// }
	// {
	//     "full": "https://localhost:8081/",
	//     "dir": "https://",
	//     "file": "localhost:8081",
	//     "file_base": "localhost:8081",
	//     "origin": "https://localhost:8081",
	//     "uri_base": "https://localhost:8081",
	//     "scheme": "https",
	//     "authority": "localhost:8081",
	//     "host": "localhost",
	//     "port": ":8081"
	// }
	// {
	//     "full": "https://localhost:8081",
	//     "dir": "https://",
	//     "file": "localhost:8081",
	//     "file_base": "localhost:8081",
	//     "origin": "https://localhost:8081",
	//     "uri_base": "https://localhost:8081",
	//     "scheme": "https",
	//     "authority": "localhost:8081",
	//     "host": "localhost",
	//     "port": ":8081"
	// }
	// {
	//     "full": "sftp://example.com/joe/bob/file.txt",
	//     "dir": "sftp://example.com/joe/bob/",
	//     "file": "file.txt",
	//     "file_base": "file",
	//     "ext": ".txt",
	//     "ext_base": ".txt",
	//     "origin": "sftp://example.com",
	//     "post_origin": "/joe/bob/file.txt",
	//     "uri_base": "sftp://example.com/joe/bob/file.txt",
	//     "scheme": "sftp",
	//     "authority": "example.com",
	//     "host": "example.com",
	//     "uri_path": "/joe/bob/file.txt"
	// }

}

func ExamplePathCut() {
	paths := []string{
		"app",
		"..subdir/test_5~fv=wwjNHrIw.js",
		"sftp://example.com/joe/bob/file.txt",
		"https://cyphr.me/coze",
		"https://cyphr.me/assets/img/cyphrme_long.png",
		"https://localhost:8081/",
		"https://localhost:8081",
	}

	for _, v := range paths {
		d, f := PathCut(v)
		fmt.Printf("dir: %s file: %s\n", d, f)
	}

	// Output:
	// dir:  file: app
	// dir: ..subdir/ file: test_5~fv=wwjNHrIw.js
	// dir: sftp://example.com/joe/bob/ file: file.txt
	// dir: https://cyphr.me/ file: coze
	// dir: https://cyphr.me/assets/img/ file: cyphrme_long.png
	// dir: https:// file: localhost:8081
	// dir: https:// file: localhost:8081
}

func TestPopulated_readmeURI(t *testing.T) {
	p := Populated("https://cyphr.me:8081/bob/joe.txt?name=ferret#nose?name=bob")
	tests := []struct{ name, got, want string }{
		{"Origin", p.Origin, "https://cyphr.me:8081"},
		{"PostOrigin", p.PostOrigin, "/bob/joe.txt?name=ferret#nose?name=bob"},
		{"URIBase", p.URIBase, "https://cyphr.me:8081/bob/joe.txt"},
		{"Quag", p.Quag, "?name=ferret#nose?name=bob"},
		{"Scheme", p.Scheme, "https"},
		{"Authority", p.Authority, "cyphr.me:8081"},
		{"Host", p.Host, "cyphr.me"},
		{"Port", p.Port, ":8081"},
		{"URIPath", p.URIPath, "/bob/joe.txt"},
		{"Query", p.Query, "name=ferret"},
		{"Fragment", p.Fragment, "nose?name=bob"},
		{"Anchor", p.Anchor, "nose"},
		{"FragmentQuery", p.FragmentQuery, "name=bob"},
		{"Dir", p.Dir, "https://cyphr.me:8081/bob/"},
		{"File", p.File, "joe.txt?name=ferret#nose?name=bob"},
		{"FileBase", p.FileBase, "joe"},
		{"Ext", p.Ext, ".txt?name=ferret#nose?name=bob"},
		{"ExtBase", p.ExtBase, ".txt?name=ferret#nose?name=bob"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}

func TestPopulated_originParts(t *testing.T) {
	// Explicit cases for Origin, PostOrigin, and URIBase, including
	// empty authority, missing authority, and a path of only "/".
	cases := []struct {
		full, origin, postOrigin, uriBase string
	}{
		{"https://cyphr.me/coze", "https://cyphr.me", "/coze", "https://cyphr.me/coze"},
		{"https://localhost:8081/", "https://localhost:8081", "", "https://localhost:8081"},
		{"https://localhost:8081", "https://localhost:8081", "", "https://localhost:8081"},
		{"https://example.com?a=1", "https://example.com", "?a=1", "https://example.com"},
		{"https://example.com#a", "https://example.com", "#a", "https://example.com"},
		{"https://example.com/#frag", "https://example.com", "#frag", "https://example.com"},
		{"http://", "http://", "", "http://"},
		{"http:///x", "http://", "/x", "http:///x"},
		{"file:///etc/passwd", "file://", "/etc/passwd", "file:///etc/passwd"},
		{"file:///", "file://", "", "file://"},
		{"mailto:joe@example.com", "", "", ""},
		{"mailto:joe@example.com?subject=hi#frag?a=b", "", "", ""},
		{"http:", "", "", ""},
		{"http:/", "", "", ""},
		{"C:/Windows/file.txt", "", "", ""},
		{"https://user:pass@example.com:99/x", "https://example.com:99", "/x", "https://example.com:99/x"},
		{"https://[::1]:8080/x", "https://[::1]:8080", "/x", "https://[::1]:8080/x"},
		{"HTTPS://Example.COM/A", "https://Example.COM", "/A", "https://Example.COM/A"},
		{"app.min.js", "", "", ""},
		{"", "", "", ""},
	}
	for _, tt := range cases {
		p := Populated(tt.full)
		if p.Origin != tt.origin || p.PostOrigin != tt.postOrigin || p.URIBase != tt.uriBase {
			t.Errorf("%q:\n  Origin     got %q want %q\n  PostOrigin got %q want %q\n  URIBase    got %q want %q",
				tt.full, p.Origin, tt.origin, p.PostOrigin, tt.postOrigin, p.URIBase, tt.uriBase)
		}
	}
}

func TestPopulated_golden(t *testing.T) {
	raw, err := os.ReadFile("testdata/populated_golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Cases []json.RawMessage `json:"cases"`
	}
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	for i, wantRaw := range golden.Cases {
		var want map[string]string
		if err := json.Unmarshal(wantRaw, &want); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		full := want["full"]
		gotRaw, err := json.Marshal(Populated(full))
		if err != nil {
			t.Fatalf("%q: %v", full, err)
		}
		var got map[string]string
		if err := json.Unmarshal(gotRaw, &got); err != nil {
			t.Fatalf("%q: %v", full, err)
		}
		if len(got) != len(want) {
			t.Errorf("%q: field count got %d want %d\n  got  %s\n  want %s", full, len(got), len(want), gotRaw, wantRaw)
			continue
		}
		for k, wv := range want {
			if got[k] != wv {
				t.Errorf("%q: %s got %q want %q", full, k, got[k], wv)
			}
		}
	}
}
