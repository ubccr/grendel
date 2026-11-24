// SPDX-FileCopyrightText: (C) 2019 Grendel Authors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package provision

import (
	"io"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/labstack/echo/v4"
)

const repoPrefix = "/repo"

// sendfileWriter gives net/http back the ReadFrom of the connection, which echo's Response hides. With it a file goes from the page cache to the socket inside the kernel, and without it every byte is copied through grendeld twice
type sendfileWriter struct {
	*echo.Response
}

func (w sendfileWriter) ReadFrom(r io.Reader) (int64, error) {
	n, err := w.Writer.(io.ReaderFrom).ReadFrom(r)
	w.Size += n
	return n, err
}

func serveFile(c echo.Context, name string) error {
	f, err := os.Open(name)
	if err != nil {
		return echo.ErrNotFound
	}
	defer f.Close()

	return serveOpened(c, f)
}

func serveOpened(c echo.Context, f http.File) error {
	fi, err := f.Stat()
	if err != nil || fi.IsDir() {
		return echo.ErrNotFound
	}

	var w http.ResponseWriter = c.Response()
	if _, ok := c.Response().Writer.(io.ReaderFrom); ok {
		w = sendfileWriter{c.Response()}
	}
	http.ServeContent(w, c.Request(), fi.Name(), fi.ModTime(), f)
	return nil
}

func serveRepo(dir string) echo.HandlerFunc {
	// http.Dir resolves a name inside dir, so a path with .. in it cannot leave the repo
	fsys := http.Dir(dir)

	return func(c echo.Context) error {
		urlPath := c.Request().URL.Path
		name := strings.TrimPrefix(urlPath, repoPrefix)

		f, err := fsys.Open(name)
		if err != nil {
			return echo.ErrNotFound
		}
		defer f.Close()

		if fi, err := f.Stat(); err == nil && fi.IsDir() {
			// relative links in the index only resolve from a path ending in a slash
			if !strings.HasSuffix(urlPath, "/") {
				return c.Redirect(http.StatusMovedPermanently, urlPath+"/")
			}
			f, err = fsys.Open(path.Join(name, "index.html"))
			if err != nil {
				return echo.ErrNotFound
			}
			defer f.Close()
		}

		return serveOpened(c, f)
	}
}
