package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"
)

// staticAsset is one embedded file prepared for serving.
type staticAsset struct {
	body []byte
	gzip []byte // nil when compressing would not make it smaller
	etag string
}

// newStaticAssetHandler serves the embedded dashboard assets.
//
// http.FileServer sends an embedded file whole on every page load: the files
// have no modification time, so there is no Last-Modified to revalidate with,
// and it never compresses. The console's scripts and styles were about 530 KB
// a visit. Here each text file is compressed once, and every file carries a
// content-derived ETag, so a repeat visit is a 304 with no body.
//
// Cache-Control is no-cache (keep it, but ask first): the paths carry no
// version, so a longer lifetime would run an old script after an upgrade.
func newStaticAssetHandler(root fs.FS) (http.Handler, error) {
	assets := map[string]staticAsset{}
	err := fs.WalkDir(root, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := fs.ReadFile(root, name)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(body)
		a := staticAsset{body: body, etag: hex.EncodeToString(sum[:8])}
		switch path.Ext(name) {
		case ".js", ".css", ".svg":
			var buf bytes.Buffer
			zw := gzip.NewWriter(&buf)
			if _, err := zw.Write(body); err != nil {
				return err
			}
			if err := zw.Close(); err != nil {
				return err
			}
			if buf.Len() < len(body) {
				a.gzip = buf.Bytes()
			}
		}
		assets[name] = a
		return nil
	})
	if err != nil {
		return nil, err
	}

	files := http.FileServer(http.FS(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		a, ok := assets[name]
		if !ok {
			files.ServeHTTP(w, r) // directories and missing files, answered as before
			return
		}
		h := w.Header()
		h.Set("Cache-Control", "no-cache")
		body, etag := a.body, a.etag
		if a.gzip != nil {
			h.Add("Vary", "Accept-Encoding")
			// A range is a slice of the plain file, so it is served from that.
			if r.Header.Get("Range") == "" && acceptsGzip(r.Header.Values("Accept-Encoding")) {
				body, etag = a.gzip, a.etag+"-gzip"
				h.Set("Content-Encoding", "gzip")
				h.Set("Content-Length", strconv.Itoa(len(body)))
			}
		}
		h.Set("ETag", `"`+etag+`"`)
		// ServeContent sets the type from the name and answers If-None-Match,
		// HEAD and Range.
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
	}), nil
}

// acceptsGzip reports whether an Accept-Encoding header allows gzip. An
// explicit q=0 is a refusal.
func acceptsGzip(values []string) bool {
	for _, coding := range strings.Split(strings.Join(values, ","), ",") {
		name, params, _ := strings.Cut(coding, ";")
		if !strings.EqualFold(strings.TrimSpace(name), "gzip") {
			continue
		}
		if q, found := strings.CutPrefix(strings.TrimSpace(params), "q="); found {
			if weight, err := strconv.ParseFloat(q, 64); err == nil && weight <= 0 {
				return false
			}
		}
		return true
	}
	return false
}
