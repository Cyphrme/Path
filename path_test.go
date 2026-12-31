package path

import (
	"bytes"
	"fmt"
	"os"
	stdpath "path"
	"testing"

	"github.com/zamicol/json5"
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
	//     "full": "/",
	//     "dir": "/"
	// }
	// {
	//     "full": "app",
	//     "post_dir": "app",
	//     "file": "app",
	//     "file_base": "app"
	// }
	// {
	//     "full": "/app",
	//     "dir": "/",
	//     "post_dir": "app",
	//     "file": "app",
	//     "file_base": "app"
	// }
	// {
	//     "full": "app.js",
	//     "post_dir": "app.js",
	//     "file": "app.js",
	//     "file_base": "app",
	//     "ext": ".js",
	//     "ext_base": ".js"
	// }
	// {
	//     "full": "app.min.js",
	//     "post_dir": "app.min.js",
	//     "file": "app.min.js",
	//     "file_base": "app",
	//     "ext": ".min.js",
	//     "ext_base": ".js"
	// }
	// {
	//     "full": "e/app.min.js",
	//     "dir": "e/",
	//     "post_dir": "app.min.js",
	//     "file": "app.min.js",
	//     "file_base": "app",
	//     "ext": ".min.js",
	//     "ext_base": ".js"
	// }
	// {
	//     "full": "/a/e/app.min.js",
	//     "dir": "/a/e/",
	//     "post_dir": "app.min.js",
	//     "file": "app.min.js",
	//     "file_base": "app",
	//     "ext": ".min.js",
	//     "ext_base": ".js"
	// }
	// {
	//     "full": "../a/e/app.min.js",
	//     "dir": "../a/e/",
	//     "post_dir": "app.min.js",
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
	//     "post_dir": "coze",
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
	//     "post_dir": "cyphrme_long.png",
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
	//     "dir": "https://localhost:8081/",
	//     "origin": "https://localhost:8081",
	//     "uri_base": "https://localhost:8081",
	//     "scheme": "https",
	//     "authority": "localhost:8081",
	//     "host": "localhost",
	//     "port": ":8081"
	// }
	// {
	//     "full": "https://localhost:8081",
	//     "dir": "https://localhost:8081",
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
	//     "post_dir": "file.txt",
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
		fmt.Printf("dir: %q file: %q\n", d, f)
	}

	// Output:
	// dir: "" file: "app"
	// dir: "..subdir/" file: "test_5~fv=wwjNHrIw.js"
	// dir: "sftp://example.com/joe/bob/" file: "file.txt"
	// dir: "https://cyphr.me/" file: "coze"
	// dir: "https://cyphr.me/assets/img/" file: "cyphrme_long.png"
	// dir: "https://localhost:8081/" file: ""
	// dir: "https://localhost:8081" file: ""
}

func TestPathCut(t *testing.T) {
	for _, s := range []string{"", "/", "a", "a/b", "dir/", "dir//", "/a/e/app.min.js"} {
		dir, file := PathCut(s)
		wantDir, wantFile := stdpath.Split(s)
		if dir != wantDir || file != wantFile {
			t.Errorf("PathCut(%q) = %q, %q; want %q, %q", s, dir, file, wantDir, wantFile)
		}
	}
}

func TestPopulated_golden(t *testing.T) {
	raw, err := os.ReadFile("testdata/populated_golden.json5")
	if err != nil {
		t.Fatal(err)
	}
	var cases []PathParts
	dec := json5.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no golden cases")
	}
	for _, want := range cases {
		got := *Populated(want.Full)
		if got != want {
			t.Errorf("%q:\ngot  %+v\nwant %+v", want.Full, got, want)
		}
		if got.Dir+got.PostDir != Normalize(got.Full) {
			t.Errorf("%q: Dir + PostDir = %q + %q, want Normalize(Full)", want.Full, got.Dir, got.PostDir)
		}
	}
}

func TestPopulate_resetsStaleFields(t *testing.T) {
	cases := []struct{ first, second string }{
		{"https://example.com:8081/bob/joe.min.txt?name=ferret#nose?name=bob", "readme"},
		{"/bob/joe.min.txt", "https://example.com"},
	}
	for _, c := range cases {
		p := Populated(c.first)
		p.Full = c.second
		p.Populate()
		if want := *Populated(c.second); *p != want {
			t.Errorf("%q then %q:\ngot  %+v\nwant %+v", c.first, c.second, *p, want)
		}
	}
}
