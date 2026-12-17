package transport

import (
	"customcomplete/internal/i18n"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/prefer"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

func testConstText(s string) i18n.TranslateFuncNoArgs {
	return func(language.Tag) string {
		return s
	}
}

func testNewMetaPath(t *testing.T, pat routepath.Pattern, pathParams map[routepath.Param]schema.Schema, title string, links meta.Links, cfg meta.ResourceConfig) *meta.Resource {
	t.Helper()
	if cfg.DocPath.IsZero() {
		cfg.DocPath = routepath.MustPath("/docs").MustJoin(strings.ToLower(strings.ReplaceAll(title, " ", "-")))
	}
	if (cfg.Post != nil || cfg.Patch != nil || cfg.Put != nil) && cfg.ModifiedSuccess == nil {
		cfg.ModifiedSuccess = testConstText(title + " modified")
	}
	if cfg.Delete != nil && cfg.Delete.Success == nil {
		cfg.Delete.Success = testConstText(title + " deleted")
	}
	mp, err := meta.NewResource(
		pat,
		pathParams,
		testConstText(title),
		testConstText(title+" desc"),
		meta.Get{Responses: meta.Responses{{Type: mediatype.HTML}}},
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
	rootPath := routepath.MustPath("/")
	textsPath := routepath.MustPath("/texts")
	itemPat := routepath.MustTemplate("/texts/{textID}")
	deleteFallback := routepath.MustTemplate("/texts/{textID}/delete")

	itemParams := map[routepath.Param]schema.Schema{
		routepath.MustParam("textID"): schema.New(schema.String),
	}

	buildFullMeta := func(t *testing.T) meta.Meta {
		t.Helper()
		itemRes, err := meta.NewResource(
			itemPat,
			itemParams,
			testConstText("Item"),
			testConstText("Item desc"),
			meta.Get{
				Responses: meta.Responses{
					{
						Type: mediatype.TextPlain,
						Schema: func(language.Tag) schema.Root {
							s := schema.New(schema.String)
							s.XConstraints.MaxBytes = 1024
							return schema.NewRootFrom(routepath.MustPath("/docs/schemas/texts/item"), s)
						},
					},
				},
			},
			meta.Links{
				meta.NewMetaLink(weblinking.Up, textsPath, testConstText("Texts")),
				meta.NewMetaLink(weblinking.Rel("http://example.com/docs/rels/delete-form"), deleteFallback, testConstText("Delete")),
			},
			meta.ResourceConfig{
				DocPath:         routepath.MustPath("/docs/item"),
				ModifiedSuccess: testConstText("Item modified"),
				Patch: &meta.Patch{
					ContentTypes:   mediatype.Types{mediatype.MergePatchJSON},
					MaxContentSize: 1024,
				},
				Put: &meta.Put{},
				Delete: &meta.Delete{
					Fallback: deleteFallback,
					Redirect: textsPath,
					Success:  testConstText("Item deleted"),
				},
			},
		)
		if err != nil {
			t.Fatalf("meta.NewResource(%s) failed: %v", itemPat, err)
		}

		m, err := meta.MergeMeta(meta.Config{RootPath: rootPath, SpecsPath: routes.DocsSpecsPath}, meta.Resources{
			rootPath: testNewMetaPath(t, rootPath, nil, "Home", meta.Links{
				meta.NewPathLink(weblinking.ServiceDoc, routes.DocsPath, testConstText("Docs"), testConstText("Docs desc")),
				meta.NewMetaLink(weblinking.Related, textsPath, testConstText("Texts")),
			}, meta.ResourceConfig{}),
			textsPath: testNewMetaPath(t, textsPath, nil, "Texts", meta.Links{
				meta.NewMetaLink(weblinking.Up, rootPath, testConstText("Home")),
				meta.NewMetaLink(weblinking.Item, itemPat, testConstText("Item")),
			}, meta.ResourceConfig{
				Post: &meta.Post{
					Requests:       map[mediatype.Type]schema.RootFunc{mediatype.URLEncoded: nil},
					MaxContentSize: 1024,
					SuccessStatus:  http.StatusCreated,
					Resource:       itemPat,
				},
			}),
			itemPat: itemRes,
			deleteFallback: testNewMetaPath(t, deleteFallback, itemParams, "Delete", meta.Links{
				meta.NewMetaLink(weblinking.Up, itemPat, testConstText("Item")),
			}, meta.ResourceConfig{}),
		})
		if err != nil {
			t.Fatalf("meta.MergeMeta failed: %v", err)
		}
		return m
	}

	t.Run("valid mux passes", func(t *testing.T) {
		m := buildFullMeta(t)
		mux := NewMux()

		mux.HandleGet(m.MustResource(rootPath), noopHandler)
		mux.HandleOptions(m.MustResource(rootPath), noopHandler)

		mux.HandleGet(m.MustResource(textsPath), noopHandler)
		mux.HandleOptions(m.MustResource(textsPath), noopHandler)
		mux.HandlePost(m.MustResource(textsPath), noopHandler)

		mux.HandleGet(m.MustResource(itemPat), noopHandler)
		mux.HandleOptions(m.MustResource(itemPat), noopHandler)
		mux.HandlePatch(m.MustResource(itemPat), noopHandler)
		mux.HandlePut(m.MustResource(itemPat), noopHandler)
		mux.HandleDelete(m.MustResource(itemPat), noopHandler)

		mux.HandleGet(m.MustResource(deleteFallback), noopHandler)
		mux.HandleOptions(m.MustResource(deleteFallback), noopHandler)

		for _, pat := range m.SortedPatterns() {
			mux.handle(m.MustResource(pat).DocPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))
		}
		mux.handle(routes.DocsPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))
		mux.handle(routes.DocsSpecsPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))
		for _, rootFunc := range m.Schemas() {
			if id := rootFunc(language.English).ID; !id.IsZero() {
				mux.handle(id.String(), http.MethodGet, http.HandlerFunc(noopHandler))
			}
		}
		for id := range ProblemSchemas() {
			mux.handle(id.String(), http.MethodGet, http.HandlerFunc(noopHandler))
		}

		if err := mux.Verify(m); err != nil {
			t.Fatalf("Verify returned unexpected error: %v", err)
		}
	})

	t.Run("missing advertised method fails", func(t *testing.T) {
		m, err := meta.MergeMeta(meta.Config{}, meta.Resources{
			textsPath: testNewMetaPath(t, textsPath, nil, "Texts", nil, meta.ResourceConfig{
				Post: &meta.Post{
					Requests:       map[mediatype.Type]schema.RootFunc{mediatype.URLEncoded: nil},
					MaxContentSize: 1024,
				},
			}),
		})
		if err != nil {
			t.Fatalf("MergeMeta failed: %v", err)
		}

		mux := NewMux()
		mux.HandleGet(m.MustResource(textsPath), noopHandler)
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
		m, err := meta.MergeMeta(meta.Config{}, meta.Resources{
			textsPath: testNewMetaPath(t, textsPath, nil, "Texts", nil, meta.ResourceConfig{}),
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
		m, err := meta.MergeMeta(meta.Config{}, meta.Resources{
			textsPath: testNewMetaPath(t, textsPath, nil, "Texts", nil, meta.ResourceConfig{}),
		})
		if err != nil {
			t.Fatalf("MergeMeta failed: %v", err)
		}

		mux := NewMux()
		mux.HandleGet(m.MustResource(textsPath), noopHandler)
		mux.HandleOptions(m.MustResource(textsPath), noopHandler)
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
		redirectTarget := routepath.MustPath("/gone")
		linkTarget := routepath.MustPath("/other")

		m := meta.NewMeta(meta.Config{}, meta.Resources{
			itemPat: testNewMetaPath(t, itemPat, itemParams, "Item", meta.Links{
				meta.NewMetaLink(weblinking.Related, linkTarget, testConstText("Other")),
			}, meta.ResourceConfig{
				Delete: &meta.Delete{
					Fallback: deleteFallback,
					Redirect: redirectTarget,
				},
			}),
		})

		mux := NewMux()
		mux.HandleGet(m.MustResource(itemPat), noopHandler)
		mux.HandleOptions(m.MustResource(itemPat), noopHandler)
		mux.HandleDelete(m.MustResource(itemPat), noopHandler)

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

	t.Run("missing DocPath, SpecsPath, path link, and schema targets fail and pass once registered", func(t *testing.T) {
		docPath := routepath.MustPath("/docs/items")
		schemaPath := routepath.MustPath("/docs/schemas/items")

		mp, err := meta.NewResource(
			textsPath,
			nil,
			testConstText("Texts"),
			testConstText("Texts desc"),
			meta.Get{
				Responses: meta.Responses{
					{
						Type: mediatype.JSON,
						Schema: func(language.Tag) schema.Root {
							return schema.NewRoot(schemaPath, map[string]schema.Schema{
								"name": schema.New(schema.String),
							})
						},
					},
				},
			},
			meta.Links{
				meta.NewPathLink(weblinking.ServiceDoc, routes.DocsPath, testConstText("Docs"), testConstText("Docs desc")),
			},
			meta.ResourceConfig{
				DocPath: docPath,
			},
		)
		if err != nil {
			t.Fatalf("meta.NewMetaPath failed: %v", err)
		}

		m := meta.NewMeta(meta.Config{SpecsPath: routes.DocsSpecsPath}, meta.Resources{textsPath: mp})
		mux := NewMux()
		mux.HandleGet(mp, noopHandler)
		mux.HandleOptions(mp, noopHandler)

		err = mux.Verify(m)
		if err == nil {
			t.Fatal("Verify expected error for missing DocPath, SpecsPath, path link, and schema, got nil")
		}
		msg := err.Error()
		for _, want := range []string{docPath.String(), routes.DocsPath.String(), routes.DocsSpecsPath.String(), schemaPath.String()} {
			if !strings.Contains(msg, want) {
				t.Errorf("joined error %q missing substring %q", msg, want)
			}
		}

		mux.handle(docPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))
		mux.handle(routes.DocsPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))
		mux.handle(routes.DocsSpecsPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))
		mux.handle(schemaPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))
		for id := range ProblemSchemas() {
			mux.handle(id.String(), http.MethodGet, http.HandlerFunc(noopHandler))
		}

		if err := mux.Verify(m); err != nil {
			t.Fatalf("Verify returned unexpected error after registering targets: %v", err)
		}
	})

	t.Run("unregistered Get.Errors schema path fails and passes once registered", func(t *testing.T) {
		docPath := routepath.MustPath("/docs/items")

		mp, err := meta.NewResource(
			textsPath,
			nil,
			testConstText("Texts"),
			testConstText("Texts desc"),
			meta.Get{
				Responses: meta.Responses{{Type: mediatype.HTML}},
				Errors: map[int]meta.Error{
					http.StatusConflict: {
						Schema:      ProblemErrorsPath,
						Description: testConstText("Conflict"),
					},
				},
			},
			nil,
			meta.ResourceConfig{DocPath: docPath},
		)
		if err != nil {
			t.Fatalf("meta.NewResource failed: %v", err)
		}

		m := meta.NewMeta(meta.Config{}, meta.Resources{textsPath: mp})
		mux := NewMux()
		mux.HandleGet(mp, noopHandler)
		mux.HandleOptions(mp, noopHandler)
		mux.handle(docPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))

		err = mux.Verify(m)
		if err == nil {
			t.Fatal("Verify expected error for unregistered Get.Errors schema, got nil")
		}
		if !strings.Contains(err.Error(), ProblemErrorsPath.String()) {
			t.Errorf("error %q missing substring %q", err.Error(), ProblemErrorsPath.String())
		}

		mux.handle(ProblemErrorsPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))
		for id := range ProblemSchemas() {
			if id != ProblemErrorsPath {
				mux.handle(id.String(), http.MethodGet, http.HandlerFunc(noopHandler))
			}
		}
		if err := mux.Verify(m); err != nil {
			t.Fatalf("Verify returned unexpected error after registering Get.Errors schema: %v", err)
		}
	})

	t.Run("unregistered ProblemSchemas fail and pass once registered", func(t *testing.T) {
		docPath := routepath.MustPath("/docs/items")
		mp := testNewMetaPath(t, textsPath, nil, "Texts", nil, meta.ResourceConfig{DocPath: docPath})
		m := meta.NewMeta(meta.Config{}, meta.Resources{textsPath: mp})

		mux := NewMux()
		mux.HandleGet(mp, noopHandler)
		mux.HandleOptions(mp, noopHandler)
		mux.handle(docPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))

		err := mux.Verify(m)
		if err == nil {
			t.Fatal("Verify expected error for unregistered ProblemSchemas, got nil")
		}
		for id := range ProblemSchemas() {
			if !strings.Contains(err.Error(), id.String()) {
				t.Errorf("error %q missing substring %q", err.Error(), id.String())
			}
		}

		for id := range ProblemSchemas() {
			mux.handle(id.String(), http.MethodGet, http.HandlerFunc(noopHandler))
		}
		if err := mux.Verify(m); err != nil {
			t.Fatalf("Verify returned unexpected error after registering ProblemSchemas: %v", err)
		}
	})
}

func TestMuxOverlapAndMethodDispatch(t *testing.T) {
	textsPath := routepath.MustPath("/texts")
	newFormPath := routepath.MustPath("/texts/new")
	itemPat := routepath.MustTemplate("/texts/{textID}")
	itemParams := map[routepath.Param]schema.Schema{
		routepath.MustParam("textID"): schema.New(schema.String),
	}

	m, err := meta.MergeMeta(meta.Config{}, meta.Resources{
		textsPath: testNewMetaPath(t, textsPath, nil, "Texts", nil, meta.ResourceConfig{}),
		newFormPath: testNewMetaPath(t, newFormPath, nil, "New Text", meta.Links{
			meta.NewMetaLink(weblinking.Up, textsPath, testConstText("Texts")),
		}, meta.ResourceConfig{}),
		itemPat: testNewMetaPath(t, itemPat, itemParams, "Item", meta.Links{
			meta.NewMetaLink(weblinking.Up, textsPath, testConstText("Texts")),
		}, meta.ResourceConfig{
			Post: &meta.Post{
				Requests:       map[mediatype.Type]schema.RootFunc{mediatype.URLEncoded: nil},
				MaxContentSize: 1024,
			},
			Patch: &meta.Patch{
				ContentTypes:   mediatype.Types{mediatype.MergePatchJSON},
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
	mux.HandleGet(m.MustResource(textsPath), noopHandler)
	mux.HandleOptions(m.MustResource(textsPath), noopHandler)

	recordHandler := func(tag string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Handler", tag)
			if id := r.PathValue("textID"); id != "" {
				w.Header().Set("X-Text-ID", id)
			}
			w.WriteHeader(http.StatusOK)
		}
	}

	mux.HandleGet(m.MustResource(newFormPath), recordHandler("new:GET"))
	mux.HandleOptions(m.MustResource(newFormPath), recordHandler("new:OPTIONS"))

	mux.HandleGet(m.MustResource(itemPat), recordHandler("item:GET"))
	mux.HandleOptions(m.MustResource(itemPat), recordHandler("item:OPTIONS"))
	mux.HandlePost(m.MustResource(itemPat), recordHandler("item:POST"))
	mux.HandlePatch(m.MustResource(itemPat), recordHandler("item:PATCH"))
	mux.HandleDelete(m.MustResource(itemPat), recordHandler("item:DELETE"))

	for _, pat := range m.SortedPatterns() {
		mux.handle(m.MustResource(pat).DocPath.String(), http.MethodGet, http.HandlerFunc(noopHandler))
	}
	for id := range ProblemSchemas() {
		mux.handle(id.String(), http.MethodGet, http.HandlerFunc(noopHandler))
	}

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
			{http.MethodPost, mediatype.URLEncoded.String(), "name=ok", "item:POST"},
			{http.MethodPatch, mediatype.MergePatchJSON.String(), `{"name":"ok"}`, "item:PATCH"},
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
		dupMux.HandleGet(m.MustResource(textsPath), noopHandler)
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic on duplicate GET /texts registration, got nil")
			}
		}()
		dupMux.HandleGet(m.MustResource(textsPath), noopHandler)
	})
}

func TestMuxCORS(t *testing.T) {
	itemsPat := routepath.MustPath("/items")
	itemPat := routepath.MustTemplate("/items/{id}")

	itemsRes := testNewMetaPath(t, itemsPat, nil, "Items", nil, meta.ResourceConfig{})
	itemRes := testNewMetaPath(
		t,
		itemPat,
		map[routepath.Param]schema.Schema{routepath.MustParam("id"): schema.New(schema.String)},
		"Item",
		nil,
		meta.ResourceConfig{
			Post: &meta.Post{
				Requests:       map[mediatype.Type]schema.RootFunc{mediatype.URLEncoded: nil},
				MaxContentSize: 64,
				Preferences:    prefer.Preferences{prefer.ReturnMinimal},
			},
			Patch: &meta.Patch{
				ContentTypes:   mediatype.Types{mediatype.MergePatchJSON},
				MaxContentSize: 64,
			},
			Delete: &meta.Delete{Redirect: itemsPat},
		},
	)

	mux := NewMux()
	optionsCalls := 0
	mux.HandleGet(itemsRes, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleOptions(itemsRes, func(w http.ResponseWriter, r *http.Request) {
		optionsCalls++
		w.Header().Set("X-Options-Handler", "called")
		WriteNoBody(w, http.StatusNoContent)
	})

	itemOptionsCalls := 0
	mux.HandleGet(itemRes, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleOptions(itemRes, func(w http.ResponseWriter, r *http.Request) {
		itemOptionsCalls++
		// Simulate missing-item 404 when accessed via normal OPTIONS.
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandlePost(itemRes, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandlePatch(itemRes, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleDelete(itemRes, func(w http.ResponseWriter, r *http.Request) {
		WriteNoBody(w, http.StatusNoContent)
	})

	assertNoPreflightHeaders := func(t *testing.T, rec *httptest.ResponseRecorder) {
		t.Helper()
		for _, h := range []string{
			"Access-Control-Allow-Methods",
			"Access-Control-Allow-Headers",
			"Access-Control-Max-Age",
		} {
			if got := rec.Header().Get(h); got != "" {
				t.Errorf("%s = %q, want empty on non-preflight response", h, got)
			}
		}
	}

	t.Run("CORS preflight short-circuits item OPTIONS handler", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/items/missing", nil)
		req.Header.Set("Origin", "https://example.org")
		req.Header.Set("Access-Control-Request-Method", "DELETE")
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
		}
		if itemOptionsCalls != 0 {
			t.Errorf("OPTIONS handler called %d times, want 0 (preflight must short-circuit)", itemOptionsCalls)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Allow-Origin = %q, want *", got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Methods"); got != "DELETE, GET, HEAD, OPTIONS, PATCH, POST" {
			t.Errorf("Allow-Methods = %q, want %q", got, "DELETE, GET, HEAD, OPTIONS, PATCH, POST")
		}
		if got := rec.Header().Get("Access-Control-Allow-Headers"); got != "*" {
			t.Errorf("Allow-Headers = %q, want *", got)
		}
		if got := rec.Header().Get("Access-Control-Max-Age"); got != "600" {
			t.Errorf("Max-Age = %q, want 600", got)
		}
		if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "" {
			t.Errorf("Expose-Headers = %q, want empty on preflight", got)
		}
	})

	t.Run("non-preflight OPTIONS runs handler and returns actual CORS headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/items", nil)
		req.Header.Set("Origin", "https://example.org")
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
		}
		if optionsCalls != 1 {
			t.Errorf("OPTIONS handler calls = %d, want 1", optionsCalls)
		}
		if got := rec.Header().Get("X-Options-Handler"); got != "called" {
			t.Errorf("X-Options-Handler = %q, want called", got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Allow-Origin = %q, want *", got)
		}
		if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "Allow, Content-Disposition, Content-Location, ETag, Link, Location, Vary" {
			t.Errorf("Expose-Headers = %q", got)
		}
		assertNoPreflightHeaders(t, rec)
	})

	t.Run("GET HEAD mutating methods and LimitBody error get actual CORS headers", func(t *testing.T) {
		wantExpose := "Allow, Content-Disposition, Content-Location, ETag, Link, Location, Vary, Accept-Post, Accept-Patch, Preference-Applied"
		for _, tc := range []struct {
			name        string
			method      string
			contentType string
			body        string
			wantStatus  int
		}{
			{"GET", http.MethodGet, "", "", http.StatusOK},
			{"HEAD", http.MethodHead, "", "", http.StatusOK},
			{"POST", http.MethodPost, mediatype.URLEncoded.String(), "a=1", http.StatusOK},
			{"PATCH", http.MethodPatch, mediatype.MergePatchJSON.String(), `{"a":1}`, http.StatusOK},
			{"DELETE", http.MethodDelete, "", "", http.StatusNoContent},
			{"POST 415 via LimitBody", http.MethodPost, "application/xml", "<x/>", http.StatusUnsupportedMediaType},
			{"POST 413 via LimitBody", http.MethodPost, mediatype.URLEncoded.String(), strings.Repeat("a", 128), http.StatusRequestEntityTooLarge},
		} {
			t.Run(tc.name, func(t *testing.T) {
				req := httptest.NewRequest(tc.method, "/items/1", strings.NewReader(tc.body))
				if tc.contentType != "" {
					req.Header.Set("Content-Type", tc.contentType)
				}
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)

				if rec.Code != tc.wantStatus {
					t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
				}
				if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
					t.Errorf("Allow-Origin = %q, want *", got)
				}
				if got := rec.Header().Get("Access-Control-Expose-Headers"); got != wantExpose {
					t.Errorf("Expose-Headers = %q, want %q", got, wantExpose)
				}
				assertNoPreflightHeaders(t, rec)
			})
		}
	})

	t.Run("405 Method Not Allowed includes Allow-Origin and Expose-Headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/items", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Allow-Origin = %q, want *", got)
		}
		if got := rec.Header().Get("Access-Control-Expose-Headers"); !strings.Contains(got, "Allow") {
			t.Errorf("Expose-Headers = %q, want Allow included", got)
		}
		assertNoPreflightHeaders(t, rec)
	})

	t.Run("unmatched path 404 includes Allow-Origin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Allow-Origin = %q, want *", got)
		}
	})
}
