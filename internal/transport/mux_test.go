package transport

import (
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/schema"
	"customcomplete/internal/weblinking"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/text/language"
)

func testConstText(s string) i18n.TranslateFuncNoArgs {
	return func(language.Tag) string {
		return s
	}
}

func testNewMetaPath(t *testing.T, pat httpath.Pattern, pathParams map[httpath.PathParam]schema.Schema, title string, links meta.Links, cfg meta.MetaPathConfig) *meta.Path {
	t.Helper()
	mp, err := meta.NewMetaPath(
		pat,
		pathParams,
		testConstText(title),
		testConstText(title+" desc"),
		meta.Get{Responses: meta.Responses{{Type: mediatypes.HTML}}},
		links,
		cfg,
	)
	if err != nil {
		t.Fatalf("meta.NewMetaPath(%s) failed: %v", pat, err)
	}
	return mp
}

func noopHandler(w http.ResponseWriter, r *http.Request) {}

func TestVerifyMux(t *testing.T) {
	rootPath := httpath.MustPath("/")
	textsPath := httpath.MustPath("/texts")
	itemPat := httpath.MustPathTemplate("/texts/{textID}")
	deleteFallback := httpath.MustPathTemplate("/texts/{textID}/delete")
	docsPath := httpath.MustPath("/docs")

	itemParams := map[httpath.PathParam]schema.Schema{
		"textID": schema.New(schema.String),
	}

	buildFullMeta := func(t *testing.T) meta.Meta {
		t.Helper()
		m, err := meta.MergeMeta(meta.Meta{
			rootPath: testNewMetaPath(t, rootPath, nil, "Home", meta.Links{
				meta.NewMetaLink(weblinking.Collection, textsPath, testConstText("Texts")),
				meta.NewMetaLink(weblinking.ServiceDoc, docsPath, testConstText("Docs")),
			}, meta.MetaPathConfig{}),
			textsPath: testNewMetaPath(t, textsPath, nil, "Texts", meta.Links{
				meta.NewMetaLink(weblinking.Up, rootPath, testConstText("Home")),
				meta.NewMetaLink(weblinking.Item, itemPat, testConstText("Item")),
			}, meta.MetaPathConfig{
				Post: &meta.Post{
					Requests:       map[mediatypes.Type]schema.RootFunc{mediatypes.URLEncoded: nil},
					MaxContentSize: 1024,
					SuccessStatus:  http.StatusCreated,
					Resource:       itemPat,
				},
			}),
			itemPat: testNewMetaPath(t, itemPat, itemParams, "Item", meta.Links{
				meta.NewMetaLink(weblinking.Up, textsPath, testConstText("Texts")),
				meta.NewMetaLink(weblinking.DeleteForm, deleteFallback, testConstText("Delete")),
			}, meta.MetaPathConfig{
				Patch: &meta.Patch{
					ContentTypes:   mediatypes.Types{mediatypes.MergePatchJSON},
					MaxContentSize: 1024,
				},
				Put: &meta.Put{
					MaxContentSize: 1024,
				},
				Delete: &meta.Delete{
					Fallback: deleteFallback,
					Redirect: textsPath,
				},
			}),
			deleteFallback: testNewMetaPath(t, deleteFallback, itemParams, "Delete", meta.Links{
				meta.NewMetaLink(weblinking.Up, itemPat, testConstText("Item")),
			}, meta.MetaPathConfig{}),
			docsPath: testNewMetaPath(t, docsPath, nil, "Docs", nil, meta.MetaPathConfig{}),
		})
		if err != nil {
			t.Fatalf("meta.MergeMeta failed: %v", err)
		}
		return m
	}

	t.Run("valid mux passes", func(t *testing.T) {
		m := buildFullMeta(t)
		mux := NewMux()

		mux.HandleGet(m.MustPath(rootPath), noopHandler)
		mux.HandleOptions(m.MustPath(rootPath), noopHandler)

		mux.HandleGet(m.MustPath(textsPath), noopHandler)
		mux.HandleOptions(m.MustPath(textsPath), noopHandler)
		mux.HandlePost(m.MustPath(textsPath), noopHandler)

		mux.HandleGet(m.MustPath(itemPat), noopHandler)
		mux.HandleOptions(m.MustPath(itemPat), noopHandler)
		mux.HandlePatch(m.MustPath(itemPat), noopHandler)
		mux.HandlePut(m.MustPath(itemPat), noopHandler)
		mux.HandleDelete(m.MustPath(itemPat), noopHandler)

		mux.HandleGet(m.MustPath(deleteFallback), noopHandler)
		mux.HandleOptions(m.MustPath(deleteFallback), noopHandler)

		mux.HandleGet(m.MustPath(docsPath), noopHandler)
		mux.HandleOptions(m.MustPath(docsPath), noopHandler)

		if err := mux.Verify(m); err != nil {
			t.Fatalf("Verify returned unexpected error: %v", err)
		}
	})

	t.Run("missing advertised method fails", func(t *testing.T) {
		m, err := meta.MergeMeta(meta.Meta{
			textsPath: testNewMetaPath(t, textsPath, nil, "Texts", nil, meta.MetaPathConfig{
				Post: &meta.Post{
					Requests:       map[mediatypes.Type]schema.RootFunc{mediatypes.URLEncoded: nil},
					MaxContentSize: 1024,
				},
			}),
		})
		if err != nil {
			t.Fatalf("MergeMeta failed: %v", err)
		}

		mux := NewMux()
		mux.HandleGet(m.MustPath(textsPath), noopHandler)
		// Missing OPTIONS and POST

		err = mux.Verify(m)
		if err == nil {
			t.Fatal("Verify expected error, got nil")
		}
		msg := err.Error()
		if !strings.Contains(msg, "OPTIONS /texts") || !strings.Contains(msg, "POST /texts") {
			t.Errorf("error %q should mention missing OPTIONS and POST", msg)
		}
	})

	t.Run("wrong or shadowed pattern fails", func(t *testing.T) {
		m, err := meta.MergeMeta(meta.Meta{
			textsPath: testNewMetaPath(t, textsPath, nil, "Texts", nil, meta.MetaPathConfig{}),
		})
		if err != nil {
			t.Fatalf("MergeMeta failed: %v", err)
		}

		mux := NewMux()
		mux.handle("/{name}", http.MethodGet, http.HandlerFunc(noopHandler))
		mux.handle("/{name}", http.MethodOptions, http.HandlerFunc(noopHandler))

		err = mux.Verify(m)
		if err == nil {
			t.Fatal("Verify expected error for shadowed pattern, got nil")
		}
		if !strings.Contains(err.Error(), `got pattern "/{name}", want "/texts"`) {
			t.Errorf("unexpected error message: %v", err)
		}
	})

	t.Run("unadvertised mutating method registered on mux fails", func(t *testing.T) {
		m, err := meta.MergeMeta(meta.Meta{
			textsPath: testNewMetaPath(t, textsPath, nil, "Texts", nil, meta.MetaPathConfig{}),
		})
		if err != nil {
			t.Fatalf("MergeMeta failed: %v", err)
		}

		mux := NewMux()
		mux.HandleGet(m.MustPath(textsPath), noopHandler)
		mux.HandleOptions(m.MustPath(textsPath), noopHandler)
		mux.handle(textsPath.String(), http.MethodPost, http.HandlerFunc(noopHandler))

		err = mux.Verify(m)
		if err == nil {
			t.Fatal("Verify expected error for unadvertised POST handler, got nil")
		}
		if !strings.Contains(err.Error(), "unadvertised handler") {
			t.Errorf("unexpected error message: %v", err)
		}
	})

	t.Run("missing Delete.Redirect, Delete.Fallback, and MetaLink targets fail and aggregate", func(t *testing.T) {
		redirectTarget := httpath.MustPath("/gone")
		linkTarget := httpath.MustPath("/other")

		m := meta.Meta{
			itemPat: testNewMetaPath(t, itemPat, itemParams, "Item", meta.Links{
				meta.NewMetaLink(weblinking.Related, linkTarget, testConstText("Other")),
			}, meta.MetaPathConfig{
				Delete: &meta.Delete{
					Fallback: deleteFallback,
					Redirect: redirectTarget,
				},
			}),
		}

		mux := NewMux()
		mux.HandleGet(m.MustPath(itemPat), noopHandler)
		mux.HandleOptions(m.MustPath(itemPat), noopHandler)
		mux.HandleDelete(m.MustPath(itemPat), noopHandler)

		err := mux.Verify(m)
		if err == nil {
			t.Fatal("Verify expected error, got nil")
		}
		msg := err.Error()
		for _, want := range []string{
			redirectTarget.String(),
			deleteFallback.String(),
			linkTarget.String(),
		} {
			if !strings.Contains(msg, want) {
				t.Errorf("joined error %q missing substring %q", msg, want)
			}
		}
	})

	t.Run("missing DocPath, SpecPath, and schema targets fail and pass once registered", func(t *testing.T) {
		docPath := httpath.MustPath("/docs/items")
		specPath := httpath.MustPath("/docs/specs")
		schemaPath := httpath.MustPath("/docs/schemas/items")

		mp, err := meta.NewMetaPath(
			textsPath,
			nil,
			testConstText("Texts"),
			testConstText("Texts desc"),
			meta.Get{
				Responses: meta.Responses{
					{
						Type: mediatypes.JSON,
						Schema: func(language.Tag) schema.Root {
							return schema.NewRoot(schemaPath, map[string]schema.Schema{
								"name": schema.New(schema.String),
							})
						},
					},
				},
			},
			nil,
			meta.MetaPathConfig{
				DocPath:  docPath,
				SpecPath: specPath,
			},
		)
		if err != nil {
			t.Fatalf("meta.NewMetaPath failed: %v", err)
		}

		m := meta.Meta{textsPath: mp}
		mux := NewMux()
		mux.HandleGet(mp, noopHandler)
		mux.HandleOptions(mp, noopHandler)

		err = mux.Verify(m)
		if err == nil {
			t.Fatal("Verify expected error for missing DocPath, SpecPath, and schema, got nil")
		}
		msg := err.Error()
		for _, want := range []string{docPath.String(), specPath.String(), schemaPath.String()} {
			if !strings.Contains(msg, want) {
				t.Errorf("joined error %q missing substring %q", msg, want)
			}
		}

		mux.handle(docPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))
		mux.handle(specPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))
		mux.handle(schemaPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))

		if err := mux.Verify(m); err != nil {
			t.Fatalf("Verify returned unexpected error after registering targets: %v", err)
		}
	})
}

func TestMuxOverlapAndMethodDispatch(t *testing.T) {
	textsPath := httpath.MustPath("/texts")
	newFormPath := httpath.MustPath("/texts/new")
	itemPat := httpath.MustPathTemplate("/texts/{textID}")
	itemParams := map[httpath.PathParam]schema.Schema{
		"textID": schema.New(schema.String),
	}

	m, err := meta.MergeMeta(meta.Meta{
		textsPath: testNewMetaPath(t, textsPath, nil, "Texts", nil, meta.MetaPathConfig{}),
		newFormPath: testNewMetaPath(t, newFormPath, nil, "New Text", meta.Links{
			meta.NewMetaLink(weblinking.Up, textsPath, testConstText("Texts")),
		}, meta.MetaPathConfig{}),
		itemPat: testNewMetaPath(t, itemPat, itemParams, "Item", meta.Links{
			meta.NewMetaLink(weblinking.Up, textsPath, testConstText("Texts")),
		}, meta.MetaPathConfig{
			Post: &meta.Post{
				Requests:       map[mediatypes.Type]schema.RootFunc{mediatypes.URLEncoded: nil},
				MaxContentSize: 1024,
			},
			Patch: &meta.Patch{
				ContentTypes:   mediatypes.Types{mediatypes.MergePatchJSON},
				MaxContentSize: 1024,
			},
			Delete: &meta.Delete{
				Redirect: textsPath,
			},
		}),
	})
	if err != nil {
		t.Fatalf("meta.MergeMeta failed: %v", err)
	}

	mux := NewMux()
	mux.HandleGet(m.MustPath(textsPath), noopHandler)
	mux.HandleOptions(m.MustPath(textsPath), noopHandler)

	recordHandler := func(tag string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Handler", tag)
			if id := r.PathValue("textID"); id != "" {
				w.Header().Set("X-Text-ID", id)
			}
			w.WriteHeader(http.StatusOK)
		}
	}

	mux.HandleGet(m.MustPath(newFormPath), recordHandler("new:GET"))
	mux.HandleOptions(m.MustPath(newFormPath), recordHandler("new:OPTIONS"))

	mux.HandleGet(m.MustPath(itemPat), recordHandler("item:GET"))
	mux.HandleOptions(m.MustPath(itemPat), recordHandler("item:OPTIONS"))
	mux.HandlePost(m.MustPath(itemPat), recordHandler("item:POST"))
	mux.HandlePatch(m.MustPath(itemPat), recordHandler("item:PATCH"))
	mux.HandleDelete(m.MustPath(itemPat), recordHandler("item:DELETE"))

	if err := mux.Verify(m); err != nil {
		t.Fatalf("Verify returned unexpected error for overlapping /texts/new and /texts/{textID}: %v", err)
	}

	t.Run("static /texts/new handles GET, HEAD, OPTIONS", func(t *testing.T) {
		for _, tc := range []struct {
			method string
			want   string
		}{
			{http.MethodGet, "new:GET"},
			{http.MethodHead, "new:GET"},
			{http.MethodOptions, "new:OPTIONS"},
		} {
			req := httptest.NewRequest(tc.method, "/texts/new", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Errorf("%s /texts/new status = %d, want %d", tc.method, rec.Code, http.StatusOK)
			}
			if got := rec.Header().Get("X-Handler"); got != tc.want {
				t.Errorf("%s /texts/new X-Handler = %q, want %q", tc.method, got, tc.want)
			}
		}
	})

	t.Run("disallowed methods on /texts/new return 405 with exact Allow and skip item LimitBody", func(t *testing.T) {
		for _, tc := range []struct {
			method      string
			contentType string
			body        string
		}{
			{http.MethodPost, "text/plain", "wrong-content-type"},
			{http.MethodPatch, "text/plain", "wrong-content-type"},
			{http.MethodDelete, "", ""},
			{http.MethodPut, "text/plain", "body"},
		} {
			req := httptest.NewRequest(tc.method, "/texts/new", strings.NewReader(tc.body))
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("%s /texts/new status = %d, want %d", tc.method, rec.Code, http.StatusMethodNotAllowed)
			}
			if got := rec.Header().Get("Allow"); got != "GET, HEAD, OPTIONS" {
				t.Errorf("%s /texts/new Allow = %q, want %q", tc.method, got, "GET, HEAD, OPTIONS")
			}
			if got := rec.Header().Get("X-Handler"); got != "" {
				t.Errorf("%s /texts/new unexpectedly reached handler %q", tc.method, got)
			}
		}
	})

	t.Run("mutating methods on /texts/{textID} dispatch to item with PathValue", func(t *testing.T) {
		for _, tc := range []struct {
			method      string
			contentType string
			body        string
			wantHandler string
		}{
			{http.MethodPost, mediatypes.URLEncoded.String(), "name=ok", "item:POST"},
			{http.MethodPatch, mediatypes.MergePatchJSON.String(), `{"name":"ok"}`, "item:PATCH"},
			{http.MethodDelete, "", "", "item:DELETE"},
		} {
			req := httptest.NewRequest(tc.method, "/texts/123", strings.NewReader(tc.body))
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Errorf("%s /texts/123 status = %d, want %d", tc.method, rec.Code, http.StatusOK)
			}
			if got := rec.Header().Get("X-Handler"); got != tc.wantHandler {
				t.Errorf("%s /texts/123 X-Handler = %q, want %q", tc.method, got, tc.wantHandler)
			}
			if got := rec.Header().Get("X-Text-ID"); got != "123" {
				t.Errorf("%s /texts/123 X-Text-ID = %q, want %q", tc.method, got, "123")
			}
		}
	})

	t.Run("duplicate method registration panics", func(t *testing.T) {
		dupMux := NewMux()
		dupMux.HandleGet(m.MustPath(textsPath), noopHandler)
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic on duplicate GET /texts registration, got nil")
			}
		}()
		dupMux.HandleGet(m.MustPath(textsPath), noopHandler)
	})
}
