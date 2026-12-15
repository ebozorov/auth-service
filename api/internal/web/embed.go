// Package web serves the built admin UI, embedded into the binary. The source is in web/
// at the repo root; `make web-build` puts the build into dist/ here, because go:embed
// cannot read files outside the module.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// FS returns the contents of dist/ (index.html, assets/, ...).
func FS() fs.FS {
	sub, _ := fs.Sub(dist, "dist")
	return sub
}
