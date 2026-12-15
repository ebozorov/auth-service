// Package web serves the built admin UI from disk. The source is in web/ at the repo root;
// `make web-build` puts the build into web/dist (docs/DECISION.md #17).
package web

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"auth-service/internal"

	"github.com/gofiber/fiber/v2"
)

// RegisterRoutes serves the UI build in dir at the root. Register it last: it answers every
// GET path not taken by other routes. Without dir/index.html it returns an error wrapping
// fs.ErrNotExist and mounts nothing.
func RegisterRoutes(router fiber.Router, dir string) error {
	return registerRoutes(router, os.DirFS(dir))
}

// registerRoutes serves files. Paths that are not files get index.html, so the React router
// handles them (e.g. /users opened directly).
func registerRoutes(router fiber.Router, files fs.FS) error {
	if _, err := fs.Stat(files, "index.html"); err != nil {
		return fmt.Errorf("web: %w (run `make web-build`)", err)
	}

	router.Get("/*", func(c *fiber.Ctx) error {
		// An unknown API path stays a JSON 404, not the UI.
		if c.Path() == internal.APIPrefix || strings.HasPrefix(c.Path(), internal.APIPrefix+"/") {
			return c.Next()
		}

		name := c.Params("*")
		if data, err := fs.ReadFile(files, name); name != "" && err == nil {
			// Files in assets/ have a content hash in their name, so they never change.
			if strings.HasPrefix(name, "assets/") {
				c.Set(fiber.HeaderCacheControl, "public, max-age=31536000, immutable")
			} else {
				c.Set(fiber.HeaderCacheControl, "no-cache")
			}
			c.Type(path.Ext(name))
			return c.Send(data)
		}
		// A missing asset is a 404, not index.html: an old tab asking for a file from the
		// previous build would otherwise get HTML as JavaScript and show a blank page.
		if strings.HasPrefix(name, "assets/") {
			return fiber.ErrNotFound
		}

		// Read each time: after a new build the old index.html would link to deleted assets.
		index, err := fs.ReadFile(files, "index.html")
		if err != nil {
			return fmt.Errorf("web: %w", err)
		}
		c.Set(fiber.HeaderCacheControl, "no-cache")
		c.Type("html")
		return c.Send(index)
	})
	return nil
}
