package web

import (
	"embed"
	"io/fs"
)

//go:embed index.html
var indexHTML []byte

//go:embed index.html
var fsys embed.FS

// FS returns the embedded web assets as an fs.FS rooted at the web directory.
func FS() fs.FS {
	sub, err := fs.Sub(fsys, ".")
	if err != nil {
		return fsys
	}
	return sub
}

// Index returns the ops page HTML.
func Index() []byte {
	out := make([]byte, len(indexHTML))
	copy(out, indexHTML)
	return out
}
