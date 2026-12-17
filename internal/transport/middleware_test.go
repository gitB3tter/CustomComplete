package transport

import (
	"customcomplete/internal/mediatypes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecover(t *testing.T) {
	t.Run("passes through", func(t *testing.T) {
		handler := Recover(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte("ok"))
		}))

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
		}
		if rec.Body.String() != "ok" {
			t.Fatalf("expected body %q, got %q", "ok", rec.Body.String())
		}
	})

	t.Run("panic before write", func(t *testing.T) {
		handler := Recover(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "public, max-age=3600")
			panic("secret invariant details")
		}))

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/boom", nil))

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
		}
		if strings.Contains(rec.Body.String(), "secret invariant details") {
			t.Fatalf("response body leaked panic message: %q", rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store, max-age=0" {
			t.Fatalf("expected Cache-Control %q, got %q", "no-store, max-age=0", got)
		}
	})

	t.Run("panic after write and flush", func(t *testing.T) {
		handler := Recover(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("partial"))
			if err := http.NewResponseController(w).Flush(); err != nil {
				t.Errorf("Flush failed through Recover wrapper: %v", err)
			}
			panic("mid-stream failure")
		}))

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stream", nil))

		if !rec.Flushed {
			t.Errorf("expected underlying ResponseWriter to be flushed")
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
		}
		if rec.Body.String() != "partial" {
			t.Fatalf("expected body %q, got %q", "partial", rec.Body.String())
		}
	})

	t.Run("re-panics ErrAbortHandler", func(t *testing.T) {
		handler := Recover(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			panic(http.ErrAbortHandler)
		}))

		defer func() {
			if v := recover(); v != http.ErrAbortHandler {
				t.Fatalf("expected panic %v, got %v", http.ErrAbortHandler, v)
			}
		}()

		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/abort", nil))
	})
}

func TestLimitBody(t *testing.T) {
	okHandler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}

	t.Run("empty body without Content-Type returns 415", func(t *testing.T) {
		h := NegotiateLanguage(LimitBody(okHandler, mediatypes.Types{mediatypes.URLEncoded}, 256))
		req := httptest.NewRequest(http.MethodPost, "/texts/1/delete", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusUnsupportedMediaType, rec.Body.String())
		}
		if got := rec.Header().Get("Accept-Post"); got != mediatypes.URLEncoded.String() {
			t.Errorf("Accept-Post = %q, want %q", got, mediatypes.URLEncoded.String())
		}
	})

	t.Run("non-empty body without Content-Type returns 415", func(t *testing.T) {
		h := NegotiateLanguage(LimitBody(okHandler, mediatypes.Types{mediatypes.URLEncoded}, 256))
		req := httptest.NewRequest(http.MethodPost, "/texts/1/delete", strings.NewReader("If-Match=abc"))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnsupportedMediaType)
		}
	})

	t.Run("non-empty body with unsupported Content-Type returns 415", func(t *testing.T) {
		h := NegotiateLanguage(LimitBody(okHandler, mediatypes.Types{mediatypes.URLEncoded}, 256))
		req := httptest.NewRequest(http.MethodPost, "/texts/1/delete", strings.NewReader("<x/>"))
		req.Header.Set("Content-Type", "application/xml")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnsupportedMediaType)
		}
	})

	t.Run("NoBody allows empty body and rejects non-empty body with 400", func(t *testing.T) {
		h := NegotiateLanguage(NoBody(okHandler))

		recEmpty := httptest.NewRecorder()
		h.ServeHTTP(recEmpty, httptest.NewRequest(http.MethodGet, "/texts", nil))
		if recEmpty.Code != http.StatusNoContent {
			t.Fatalf("empty body status = %d, want %d", recEmpty.Code, http.StatusNoContent)
		}

		recBody := httptest.NewRecorder()
		h.ServeHTTP(recBody, httptest.NewRequest(http.MethodGet, "/texts", strings.NewReader("unexpected")))
		if recBody.Code != http.StatusBadRequest {
			t.Fatalf("non-empty body status = %d, want %d", recBody.Code, http.StatusBadRequest)
		}
	})

	t.Run("ContentLength exceeding maxBodySize returns 413", func(t *testing.T) {
		h := NegotiateLanguage(LimitBody(okHandler, mediatypes.Types{mediatypes.URLEncoded}, 10))
		req := httptest.NewRequest(http.MethodPost, "/texts/1/delete", strings.NewReader("If-Match=1234567890"))
		req.Header.Set("Content-Type", mediatypes.URLEncoded.String())
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
		}
	})
}
