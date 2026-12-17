package transport

import (
	"customcomplete/internal/i18n"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

func TestPrebakedCachePathCORSHeaders(t *testing.T) {
	path := routepath.MustPath("/docs/specs")
	escapePath := routepath.MustPath("/docs")

	escapes := make(map[language.Tag]weblinking.Link, len(i18n.SupportedLanguages))
	links := make(map[language.Tag]weblinking.Links, len(i18n.SupportedLanguages))
	content := make(map[language.Tag][]byte, len(i18n.SupportedLanguages))
	for _, langTag := range i18n.SupportedLanguages {
		up := weblinking.New(weblinking.Up, escapePath.URL())
		escapes[langTag] = up
		links[langTag] = weblinking.Links{
			weblinking.New(weblinking.Self, path.URL()),
			up,
		}
		content[langTag] = []byte(`{"openapi":"3.1.0"}`)
	}

	cachePath := NewCachePath(path, escapes, links).With(mediatype.OpenAPIJSON, content)

	mux := NewMux()
	cachePath.RegisterOn(mux, "")
	handler := NegotiateLanguage(mux)

	t.Run("CORS preflight OPTIONS", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, path.String(), nil)
		req.Header.Set("Origin", "https://example.org")
		req.Header.Set("Access-Control-Request-Method", http.MethodGet)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("OPTIONS preflight status = %d, want %d", rec.Code, http.StatusNoContent)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "*")
		}
		if got := rec.Header().Get("Access-Control-Allow-Methods"); got != "GET, HEAD, OPTIONS" {
			t.Errorf("Access-Control-Allow-Methods = %q, want %q", got, "GET, HEAD, OPTIONS")
		}
		if got := rec.Header().Get("Access-Control-Allow-Headers"); got != "*" {
			t.Errorf("Access-Control-Allow-Headers = %q, want %q", got, "*")
		}
		if got := rec.Header().Get("Access-Control-Max-Age"); got != "600" {
			t.Errorf("Access-Control-Max-Age = %q, want %q", got, "600")
		}
		if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "" {
			t.Errorf("Access-Control-Expose-Headers = %q, want empty on preflight", got)
		}
	})

	t.Run("non-preflight OPTIONS", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, path.String(), nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("OPTIONS status = %d, want %d", rec.Code, http.StatusNoContent)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "*")
		}
		if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "Allow, ETag, Link, Vary" {
			t.Errorf("Access-Control-Expose-Headers = %q, want %q", got, "Allow, ETag, Link, Vary")
		}
		if got := rec.Header().Get("Allow"); got != "GET, HEAD, OPTIONS" {
			t.Errorf("Allow = %q, want %q", got, "GET, HEAD, OPTIONS")
		}
		if got := rec.Header().Get("Link"); got == "" {
			t.Error("non-preflight OPTIONS missing Link header")
		}
	})

	var etag string
	t.Run("GET 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, path.String(), nil)
		req.Header.Set("Accept", mediatype.OpenAPIJSON.String())
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "*")
		}
		if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "Allow, ETag, Link, Vary" {
			t.Errorf("Access-Control-Expose-Headers = %q, want %q", got, "Allow, ETag, Link, Vary")
		}
		etag = rec.Header().Get("ETag")
		if etag == "" {
			t.Fatal("GET 200 response missing ETag")
		}
	})

	t.Run("GET 304", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, path.String(), nil)
		req.Header.Set("Accept", mediatype.OpenAPIJSON.String())
		req.Header.Set("If-None-Match", etag)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotModified {
			t.Fatalf("GET status = %d, want %d", rec.Code, http.StatusNotModified)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "*")
		}
		if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "Allow, ETag, Link, Vary" {
			t.Errorf("Access-Control-Expose-Headers = %q, want %q", got, "Allow, ETag, Link, Vary")
		}
	})

	t.Run("GET 406", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, path.String(), nil)
		req.Header.Set("Accept", "application/xml")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotAcceptable {
			t.Fatalf("GET status = %d, want %d", rec.Code, http.StatusNotAcceptable)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "*")
		}
		if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "Allow, ETag, Link, Vary" {
			t.Errorf("Access-Control-Expose-Headers = %q, want %q", got, "Allow, ETag, Link, Vary")
		}
	})

	t.Run("POST 405", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, path.String(), nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("POST status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "*")
		}
		if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "Allow, ETag, Link, Vary" {
			t.Errorf("Access-Control-Expose-Headers = %q, want %q", got, "Allow, ETag, Link, Vary")
		}
	})
}
