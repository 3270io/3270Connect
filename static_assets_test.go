package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStaticAssets(t *testing.T) {
	root, err := fs.Sub(dashboardTemplateFS, "templates/static")
	if err != nil {
		t.Fatal(err)
	}
	h, err := newStaticAssetHandler(root)
	if err != nil {
		t.Fatal(err)
	}
	get := func(name string, headers map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/"+name, nil)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	const script = "js/dashboard.js"
	want, err := fs.ReadFile(root, script)
	if err != nil {
		t.Fatal(err)
	}

	zipped := get(script, map[string]string{"Accept-Encoding": "gzip, deflate, br"})
	if zipped.Code != http.StatusOK || zipped.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("status %d, encoding %q, want a gzip 200", zipped.Code, zipped.Header().Get("Content-Encoding"))
	}
	if !strings.Contains(zipped.Header().Get("Content-Type"), "javascript") {
		t.Errorf("Content-Type %q", zipped.Header().Get("Content-Type"))
	}
	if zipped.Body.Len()*3 > len(want) {
		t.Errorf("sent %d bytes for a %d byte script", zipped.Body.Len(), len(want))
	}
	zr, err := gzip.NewReader(zipped.Body)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(zr); err != nil || !bytes.Equal(got, want) {
		t.Errorf("the compressed script does not unpack to the file (%v)", err)
	}

	for _, encoding := range []string{"", "br", "gzip;q=0"} {
		plain := get(script, map[string]string{"Accept-Encoding": encoding})
		if plain.Header().Get("Content-Encoding") != "" || !bytes.Equal(plain.Body.Bytes(), want) {
			t.Errorf("Accept-Encoding %q was not answered with the plain file", encoding)
		}
		if plain.Header().Get("ETag") == zipped.Header().Get("ETag") {
			t.Errorf("the plain and compressed bodies share an ETag")
		}
	}

	again := get(script, map[string]string{"Accept-Encoding": "gzip", "If-None-Match": zipped.Header().Get("ETag")})
	if again.Code != http.StatusNotModified || again.Body.Len() != 0 {
		t.Errorf("a repeat visit got %d with %d bytes, want an empty 304", again.Code, again.Body.Len())
	}

	part := get(script, map[string]string{"Accept-Encoding": "gzip", "Range": "bytes=0-9"})
	if part.Code != http.StatusPartialContent || !bytes.Equal(part.Body.Bytes(), want[:10]) {
		t.Errorf("a range got %d %q", part.Code, part.Body.Bytes())
	}

	if image := get("images/logo.png", map[string]string{"Accept-Encoding": "gzip"}); image.Code != http.StatusOK || image.Header().Get("Content-Encoding") != "" || image.Header().Get("ETag") == "" {
		t.Errorf("an image got %d, encoding %q, ETag %q", image.Code, image.Header().Get("Content-Encoding"), image.Header().Get("ETag"))
	}
	if missing := get("js/nothing.js", nil); missing.Code != http.StatusNotFound {
		t.Errorf("a missing file got %d", missing.Code)
	}
}

func BenchmarkStaticDashboardScript(b *testing.B) {
	root, err := fs.Sub(dashboardTemplateFS, "templates/static")
	if err != nil {
		b.Fatal(err)
	}
	optimised, err := newStaticAssetHandler(root)
	if err != nil {
		b.Fatal(err)
	}
	for _, bc := range []struct {
		name string
		h    http.Handler
	}{{"FileServer", http.FileServer(http.FS(root))}, {"StaticAssets", optimised}} {
		b.Run(bc.name, func(b *testing.B) {
			req := httptest.NewRequest(http.MethodGet, "/js/dashboard.js", nil)
			req.Header.Set("Accept-Encoding", "gzip")
			sent := 0
			for b.Loop() {
				rec := httptest.NewRecorder()
				bc.h.ServeHTTP(rec, req)
				sent = rec.Body.Len()
			}
			b.ReportMetric(float64(sent), "bytes-sent/op")
		})
	}
}
