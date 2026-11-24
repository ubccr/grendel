// SPDX-FileCopyrightText: (C) 2019 Grendel Authors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package provision

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// repoServer serves a repo over a real connection, since a test recorder has no ReadFrom and files would not be sent the way a node gets them
func repoServer(t *testing.T, seen *echo.Response) (dir string, get func(path string, header ...string) (*http.Response, string)) {
	t.Helper()

	root := t.TempDir()
	dir = filepath.Join(root, "repo")
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "os", "docs"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "empty"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "os", "vmlinuz"), []byte("0123456789"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "os", "docs", "index.html"), []byte("<p>docs</p>"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "secret"), []byte("outside the repo"), 0o644))

	e := newTestEcho(t)
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := next(c)
			if seen != nil {
				*seen = *c.Response()
			}
			return err
		}
	})
	repo := serveRepo(dir)
	e.GET(repoPrefix, repo)
	e.GET(repoPrefix+"/*", repo)
	srv := httptest.NewServer(e)
	t.Cleanup(srv.Close)

	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return dir, func(path string, header ...string) (*http.Response, string) {
		t.Helper()

		req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
		require.NoError(t, err)
		// set after parsing, so a path with .. or an escaped slash in it is sent as written
		req.URL.RawPath = path
		req.URL.Path, err = url.PathUnescape(path)
		require.NoError(t, err)
		for i := 0; i+1 < len(header); i += 2 {
			req.Header.Set(header[i], header[i+1])
		}
		res, err := client.Do(req)
		require.NoError(t, err)
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		return res, string(body)
	}
}

func TestRepoServesFiles(t *testing.T) {
	var seen echo.Response
	_, get := repoServer(t, &seen)

	res, body := get("/repo/os/vmlinuz")
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "0123456789", body)
	assert.Equal(t, "10", res.Header.Get("Content-Length"))
	assert.Equal(t, http.StatusOK, seen.Status, "echo still sees what was sent")
	assert.EqualValues(t, 10, seen.Size)
	assert.True(t, seen.Committed)

	res, body = get("/repo/os/vmlinuz", "Range", "bytes=2-5")
	assert.Equal(t, http.StatusPartialContent, res.StatusCode)
	assert.Equal(t, "2345", body)

	res, _ = get("/repo/os/missing")
	assert.Equal(t, http.StatusNotFound, res.StatusCode)
}

func TestRepoDirectories(t *testing.T) {
	_, get := repoServer(t, nil)

	res, _ := get("/repo/os/docs")
	assert.Equal(t, http.StatusMovedPermanently, res.StatusCode)
	assert.Equal(t, "/repo/os/docs/", res.Header.Get("Location"))

	res, body := get("/repo/os/docs/")
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "<p>docs</p>", body)

	res, _ = get("/repo/empty/")
	assert.Equal(t, http.StatusNotFound, res.StatusCode, "a directory with no index is not listed")

	res, _ = get("/repo")
	assert.Equal(t, http.StatusMovedPermanently, res.StatusCode)
	assert.Equal(t, "/repo/", res.Header.Get("Location"))

	res, _ = get("/repository/os/vmlinuz")
	assert.Equal(t, http.StatusNotFound, res.StatusCode, "only paths under /repo/ are the repo")
	res, _ = get("/repoos/vmlinuz")
	assert.Equal(t, http.StatusNotFound, res.StatusCode)
}

func TestRepoStaysInsideItsDirectory(t *testing.T) {
	dir, get := repoServer(t, nil)

	for _, path := range []string{"/repo/../secret", "/repo/os/../../secret", "/repo/..%2fsecret", "/repo//../secret"} {
		res, body := get(path)
		assert.Equal(t, http.StatusNotFound, res.StatusCode, path)
		assert.NotContains(t, body, "outside the repo", path)
	}

	// a mirror kept on another filesystem is linked into the repo, so a link out of it is followed
	require.NoError(t, os.Symlink(filepath.Join(filepath.Dir(dir), "secret"), filepath.Join(dir, "linked")))
	res, body := get("/repo/linked")
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "outside the repo", body)
}

func TestServeFileRefusesDirectory(t *testing.T) {
	e := newTestEcho(t)
	c := e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())

	assert.ErrorIs(t, serveFile(c, t.TempDir()), echo.ErrNotFound)
}

type readFromRecorder struct {
	*httptest.ResponseRecorder
	calls int
}

func (r *readFromRecorder) ReadFrom(src io.Reader) (int64, error) {
	r.calls++
	return io.Copy(r.ResponseRecorder, src)
}

func TestServeFileHandsTheFileToTheConnection(t *testing.T) {
	file := filepath.Join(t.TempDir(), "vmlinuz")
	require.NoError(t, os.WriteFile(file, []byte("0123456789"), 0o644))

	rec := &readFromRecorder{ResponseRecorder: httptest.NewRecorder()}
	e := newTestEcho(t)
	c := e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), rec)

	require.NoError(t, serveFile(c, file))
	assert.Equal(t, 1, rec.calls, "the file is sent by the connection, not copied through a buffer")
	assert.Equal(t, "0123456789", rec.Body.String())
	assert.EqualValues(t, 10, c.Response().Size)
}
