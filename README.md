# Path
-------------------------------------

Path is a library that enumerates path parts, including files and URI's.  


# URI's
```
                        Full path                          
                            |                              
/‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾\
https://cyphr.me:8081/bob/joe.txt?name=ferret#nose?name=bob
\___/   \___________/\__________/ \_________/ \___________/
  |            |           |            |           |      
scheme     authority    URI path       query      fragment  
        \______/\___/                         \__/\_______/
           |       |                            |      |   
          host     port                      anchor  fquery 
\___________________/\____________________________________/
          |                            |                   
        origin                      post origin            
\_______________________________/\________________________/
                 |                           |             
              URI base                      quag            
\________________________/\_______________________________/
            |                             |
           Dir                        Post Dir
```

Naming for URI Paths
| Name                 | Example                     |
| -------------------- | --------------------------- |
| Full path            | https://cyphr.me:8081/bob/joe.txt?name=ferret#nose?name=bob |
| Origin               | https://cyphr.me:8081                                       |
| PostOrigin           | /bob/joe.txt?name=ferret#nose?name=bob                      |
| URIBase              | https://cyphr.me:8081/bob/joe.txt                           |
| Quag                 | ?name=ferret#nose?name=bob                                  |
| Scheme               | https                       |
| Authority            | cyphr.me:8081               |
| Host                 | cyphr.me                    |
| Port                 | :8081                       |
| URIPath              | /bob/joe.txt                |
| Query                | name=ferret                 |
| Fragment             | nose?name=bob               |
| Anchor               | nose                        |
| FragmentQuery        | name=bob                    |
| Dir                  | https://cyphr.me:8081/bob/                                  |
| Post Dir             | joe.txt?name=ferret#nose?name=bob                           |

Additionally, the file path information will be populated. 
| Name                 | Example                              |
| -------------------- | ------------------------------------ |
| Dir                  | https://cyphr.me:8081/bob/           |
| Post Dir             | joe.txt?name=ferret#nose?name=bob    |
| File (filename)      | joe.txt                              |
| FileBase             | joe                                  |
| Extension (ext)      | .txt                                 |
| Extension base       | .txt                                 |


`Dir` is everything up to and including the last `/` in the path, and `PostDir`
is everything after it, so `Dir + PostDir` equals `Normalize(Full)`.  This follows
Go's `path.Split`.  For URIs, only the URI path is split; the scheme and authority
stay together in `Dir`, and the quag does not affect the split.  If a URI path
has no `/`, `Dir` is the scheme and colon, plus any authority.

`File`, `FileBase`, `Ext`, and `ExtBase` come from the last path segment.  When
the path ends in `/`, these fields are empty.

| Input | Dir | Post Dir | File |
| --- | --- | --- | --- |
| `/` | `/` | *(empty)* | *(empty)* |
| `/aaaaa/eeeee/` | `/aaaaa/eeeee/` | *(empty)* | *(empty)* |
| `dir//` | `dir//` | *(empty)* | *(empty)* |
| `a` | *(empty)* | `a` | `a` |
| `https://example.com` | `https://example.com` | *(empty)* | *(empty)* |
| `https://example.com/` | `https://example.com/` | *(empty)* | *(empty)* |
| `https://example.com?a=1` | `https://example.com` | `?a=1` | *(empty)* |
| `https://example.com/?a=1` | `https://example.com/` | `?a=1` | *(empty)* |
| `mailto:joe@example.com` | `mailto:` | `joe@example.com` | `joe@example.com` |

`PathCut` uses the same split, but does not remove a query or fragment.

# Origin, PostOrigin, and URIBase

These fields are populated only when the URI has an authority (`scheme://...`),
including an empty authority such as `http://` or `file:///etc/passwd`.  They
are left empty for opaque URIs (`mailto:joe@example.com`) and path-only URIs
(`http:/x`, `c:/Windows/file.txt`).

| Field      | Construction              | Example                                      |
| ---------- | ------------------------- | -------------------------------------------- |
| Origin     | `scheme + "://" + authority` | `https://cyphr.me:8081`                   |
| PostOrigin | `URIPath + Quag`          | `/bob/joe.txt?name=ferret#nose?name=bob`     |
| URIBase    | `Origin + URIPath`        | `https://cyphr.me:8081/bob/joe.txt`          |

If the URI path is only `/`, `URIPath` is left empty.  In that case `Origin`
and `URIBase` are the same, and `PostOrigin` is just the quag (if any).  For
example, `https://localhost:8081/` has Origin and URIBase
`https://localhost:8081` and an empty PostOrigin.

# File Path

```
        Full path          
            |              
/‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾\     
/aaaaa/eeeee/app.min.js    
\___________/\________/    
       |         |         
  directory     file       
             \__/\___/    
              |     |     
           base    ext    
                    \__/  
                      |   
                  ext_base
```

File path parts
| Name                 | Example                              |
| -------------------- | ------------------------------------ |
| Full path            | /aaaaa/eeeee/app.min.js              |
| Dir                  | /aaaaa/eeeee/                        |
| Post Dir             | app.min.js                           |
| File (filename)      | app.min.js                           |
| FileBase             | app                                  |
| Extension (ext)      | .min.js                              |
| Ext Base (ext_base)  | .js                                  |

Without a file name, the trailing slash stays in `Dir`:
| Name                 | Example                              |
| -------------------- | ------------------------------------ |
| Full path            | /aaaaa/eeeee/                        |
| Dir                  | /aaaaa/eeeee/                        |
| Post Dir             | *(empty)*                            |
| File (filename)      | *(empty)*                            |

If the starting slash is not included in input, it is not included in
output.  This also applies to relative references.  

## Normalization
`Normalize` converts Windows drive paths (`C:\...` or `C:/...`) and UNC paths
(`\\server\share\...`) to forward slashes.  URIs and Unix paths are unchanged,
including relative paths such as `a\b.txt`, because a backslash is a legal Unix
filename character.

`Populate` normalizes its input first.  `Full` keeps the original input, and all
other parts use the normalized form.  For example, `C:\a\b.txt` gives `Dir`
`C:/a/` and `PostDir` `b.txt`.  `C:\a\` gives `Dir` `C:/a/` and an empty
`PostDir`.  `PathCut` itself only splits on `/`; pass it `Normalize(s)` to split a
Windows path.

# Query Parameters, Fragment Anchors, and Fragment Query Parameters
URIPath supports normal URL **query** parameters.  It also supports **fragment
query** parameters.  Unlike query parameters, fragments are not sent to the
server from the browser, which makes fragments **ideal for sensitive
information**.  We recommend applications use fragment query parameters over
query parameters when possible.   

    https://example.com:8042/over/there?name=ferret#nose?name=bob
    \_____________________________________________/\____________/
               |                                          |
       Sent to the server                            Kept local

For example, the browser requests only `https://example.com` when supplied the
URL `https://example.com#test` and does not include `#test` in the request.
Example.com is unaware of `#test`.

Fragment query parameters are located after the first `#`, then after the next
`?`.  It is ended by the end of the URL, by the next `?`, or other fragment
scheme like the delimiter `:~:`.  

If query parameter and fragment query parameter are set to the same key name,
the fragment query parameter takes precedence.  

Parts of the URL:

    foo://example.com:8042/over/there?name=ferret#nose?name=bob
    \_/   \______________/\_________/ \_________/ \___________/
     |           |            |            |            |
    scheme    authority      path         query      fragment


Where `nose?name=bob` is the **fragment**, `nose` is the **fragment anchor**,
and `name=bob` is the **fragment query**. 

Note: like the query and the fragment, the fragment query excludes its `?` delimiter, which is only a separator (per RFC 3986).

See [RFC 3986 for query
parameters](https://www.rfc-editor.org/rfc/rfc3986#section-3.5) and [Wikipedia](https://en.wikipedia.org/wiki/URI_fragment).

Fragment queries also have the advantage of not having size limits like normal
queries, although this is browser dependent.  Fragment query parameters are
"non-standard", but we hope it is useful enough to eventually standardize
through an RFC or other means.  


## Quag

We found it useful to name a super set of query and fragment, dubbed `quag`.
The quag includes `?` and `#`.

    foo://example.com:8042/over/there?name=ferret#nose?name=bob
    \_/   \______________/\_________/ \_________/ \___________/
     |           |            |            |            |
    scheme    authority      path         query       fragment
                                     \_________________________/
                                                  | 
                                                 quag


# See also:
- [PathJS](https://github.com/Cyphrme/PathJS) (JavaScript port)
- [FileVer][FileVer]
- [URLFormJS](https://github.com/Cyphrme/URLFormJS)



----------------------------------------------------------------------
# Attribution, Trademark notice, and License
Path is released under The 3-Clause BSD License. 

"Cyphr.me" is a trademark of Cypherpunk, LLC. The Cyphr.me logo is all rights
reserved Cypherpunk, LLC and may not be used without permission.

[FileVer]:https://github.com/Cyphrme/FileVer