package path

import (
	"fmt"
	"net/url"
	stdpath "path"
	"strings"

	"github.com/cyphrme/coz"
)

// Values are empty when not applicable. See README for naming.
type PathParts struct {
	Full     string `json:"full"`                //  The full path, relative or absolute. E.g. `e/app~fv=4mIbJJPq.min.js`.
	Dir      string `json:"dir,omitempty"`       // Everything up to and including the last "/" of the path.  E.g. `e/`.
	PostDir  string `json:"post_dir,omitempty"`  // Everything after Dir: file name plus the raw quag; may be empty.  E.g. `joe.txt?name=ferret#nose?name=bob`.
	File     string `json:"file,omitempty"`      // Just the file, no directory.  E.g. `app~fv=4mIbJJPq.min.js`.
	FileBase string `json:"file_base,omitempty"` // No dir, extension, or version. E.g. `app`.
	Ext      string `json:"ext,omitempty"`       // Extension.  Includes "sub" extensions.  E.g. `min.js`.
	ExtBase  string `json:"ext_base,omitempty"`  // Base Extension, furthest to the right.  E.g. `.js`

	// Example: https://example.com:8081/bob/joe.txt?name=ferret#nose?name=bob
	Origin        string `json:"origin,omitempty"`         // e.g. `https://example.com:8081`
	PostOrigin    string `json:"post_origin,omitempty"`    // e.g. `/bob/joe.txt?name=ferret#nose?name=bob`
	URIBase       string `json:"uri_base,omitempty"`       // e.g. `https://example.com:8081/bob/joe.txt`
	Scheme        string `json:"scheme,omitempty"`         // e.g. `https`
	Authority     string `json:"authority,omitempty"`      // e.g. `example.com:8081`
	Host          string `json:"host,omitempty"`           // e.g. `example.com`
	Port          string `json:"port,omitempty"`           // e.g. `:8081`
	URIPath       string `json:"uri_path,omitempty"`       // e.g. `/bob/joe.txt` // TODO think about putting this up above.
	Query         string `json:"query,omitempty"`          // e.g. `name=ferret`
	Fragment      string `json:"fragment,omitempty"`       // e.g. `nose?name=bob`
	Anchor        string `json:"anchor,omitempty"`         // e.g. `nose`
	FragmentQuery string `json:"fragment_query,omitempty"` // e.g. `name=bob`
	Quag          string `json:"quag,omitempty"`           // e.g. `?name=ferret#nose?name=bob`
}

// Populate populates PathParts from FullPath.  Populates FileVer only if
// FileVer exists, but other FileVer specific fields will populate regardless
// (such as Bare).
func (p *PathParts) Populate() {
	*p = PathParts{Full: p.Full}
	normalized := Normalize(p.Full)
	u, err := url.Parse(normalized)
	full := normalized
	// For a URI, file parts come from the raw path only, without the query
	// or fragment.  Plain file paths (no scheme) are used as given.
	if err == nil && u.Scheme != "" {
		if i := strings.IndexAny(full, "?#"); i >= 0 {
			full = full[:i]
		}
	}
	p.Dir, p.File = cutPath(full, err == nil && u.Scheme != "")
	// Keep the exact remainder so that Dir + PostDir reconstructs the normalized input,
	// including empty query or fragment delimiters.
	p.PostDir = normalized[len(p.Dir):]

	// strings.Cut splits on first instance of char but excludes first "." in ext.
	var found bool
	p.FileBase, p.Ext, found = strings.Cut(p.File, ".")
	if found {
		p.Ext = "." + p.Ext // add back "." 😞
	}
	li := strings.LastIndex(p.File, ".")
	if li > 0 {
		p.ExtBase = string(p.File[li:])
	}
	// URL.  Will not populate unless scheme is present.
	if err != nil || u.Scheme == "" {
		return
	}
	p.Scheme = u.Scheme
	p.Authority = u.Host
	p.Host, p.Port, found = strings.Cut(u.Host, ":")
	if found {
		p.Port = ":" + p.Port // add back ":" 😞
	}
	// Do not include the path separator if the path is only the path separator.
	if u.Path != "/" {
		p.URIPath = u.Path
	}
	p.Query = u.RawQuery
	p.Fragment = u.Fragment // Note: Fragment is not sent by browsers on requests.
	p.Anchor, p.FragmentQuery, found = strings.Cut(p.Fragment, "?")
	if p.Query != "" {
		p.Quag += "?" + p.Query
	}
	if p.Fragment != "" {
		p.Quag += "#" + p.Fragment
	}

	// Origin, PostOrigin, and URIBase are only populated for URIs with an
	// authority component (scheme://...), including an empty authority such
	// as "http://" or "file:///etc/passwd".
	//
	// Origin is scheme + "://" + authority, PostOrigin is URIPath + Quag,
	// and URIBase is Origin + URIPath.
	if hasAuthority(normalized) {
		p.Origin = p.Scheme + "://" + p.Authority
		p.PostOrigin = p.URIPath + p.Quag
		p.URIBase = p.Origin + p.URIPath
	}
}

// hasAuthority reports whether full includes a "//" authority after the
// scheme, as in "https://example.com" or "http://".  Opaque URIs
// ("mailto:x") and path-only URIs ("http:/x", "c:/Windows") return false.
func hasAuthority(full string) bool {
	s, _, _ := strings.Cut(full, "#")
	_, rest, found := strings.Cut(s, ":")
	if !found {
		return false
	}
	rest, _, _ = strings.Cut(rest, "?")
	return strings.HasPrefix(rest, "//")
}

// Normalize converts a Windows drive path (C:\... or C:/...) or UNC path
// (\\server\share\...) to forward slashes.  URIs and Unix paths, including
// relative names containing a backslash, are returned unchanged.
func Normalize(s string) string {
	if len(s) >= 3 && ((s[0] >= 'A' && s[0] <= 'Z') || (s[0] >= 'a' && s[0] <= 'z')) &&
		s[1] == ':' && (s[2] == '\\' || s[2] == '/') {
		return strings.ReplaceAll(s, "\\", "/")
	}
	if strings.HasPrefix(s, `\\`) {
		i := strings.IndexAny(s[2:], `\/`)
		if i > 0 {
			share := s[2+i+1:]
			if share != "" && share[0] != '\\' && share[0] != '/' {
				return strings.ReplaceAll(s, "\\", "/")
			}
		}
	}
	return s
}

// Populated returns a populated PathParts struct.
func Populated(fullPath string) *PathParts {
	p := &PathParts{Full: fullPath}
	p.Populate()
	return p
}

// PathCut splits s after its last "/", returning the directory and file name.
// For plain paths, it is the same as path.Split: trailing slashes are kept in
// the directory, and PathCut("") returns two empty strings.
//
// For a URI that parses successfully, PathCut cuts only within the URI path,
// never inside the scheme or authority.  If the URI path contains no "/", Dir
// is everything before that path (the scheme and colon, plus any authority).
// Unlike Populate, PathCut does not strip a query or fragment; it splits s as
// given.
func PathCut(s string) (dir, file string) {
	u, err := url.Parse(s)
	return cutPath(s, err == nil && u.Scheme != "")
}

func cutPath(s string, uri bool) (dir, file string) {
	if !uri {
		return stdpath.Split(s)
	}
	// Skip the scheme and its colon.
	start := strings.IndexByte(s, ':') + 1
	if strings.HasPrefix(s[start:], "//") {
		start += 2
		if i := strings.IndexAny(s[start:], "/?#"); i >= 0 {
			start += i
		} else {
			start = len(s)
		}
	}
	dir, file = stdpath.Split(s[start:])
	return s[:start] + dir, file
}

func PrintPretty(s any) {
	json, err := coz.MarshalPretty(s)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(json))
}
