package suggestions

import (
	"customcomplete/internal/cache"
	"customcomplete/internal/catalog"
	"customcomplete/internal/constraints"
	"customcomplete/internal/errs"
	"customcomplete/internal/i18n"
	"customcomplete/internal/meta"
	"customcomplete/internal/progress"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"customcomplete/internal/store"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

func TestParseSource(t *testing.T) {
	resources, err := Meta()
	if err != nil {
		t.Fatalf("Meta(): %v", err)
	}
	metaGet := meta.NewMeta(meta.Config{}, resources).Must(routes.SuggestionsPath, language.English, nil)

	t.Run("accepts valid item path", func(t *testing.T) {
		got, err := parseSource(metaGet, url.Values{"source": {"/texts/42"}}, language.English)
		if err != nil {
			t.Fatalf("parseSource(/texts/42) error: %v", err)
		}
		if got == nil || *got != catalog.DocumentID(42) {
			t.Fatalf("parseSource(/texts/42) = %v, want 42", got)
		}
	})

	for _, bad := range []string{"/other/42", "/texts/0", "/texts/-1", "/texts/abc", "/texts", "/texts/42/file", "texts/42", ""} {
		t.Run("rejects "+bad, func(t *testing.T) {
			got, err := parseSource(metaGet, url.Values{"source": {bad}}, language.English)
			if err == nil || got != nil {
				t.Fatalf("parseSource(%q) = (%v, %v), want (nil, error)", bad, got, err)
			}
			errField, ok := errors.AsType[*errs.Field](err)
			if !ok {
				t.Fatalf("parseSource(%q) error type = %T, want *errs.Field", bad, err)
			}
			if errField.Name != "source" {
				t.Errorf("parseSource(%q) field = %q, want %q", bad, errField.Name, "source")
			}
		})
	}
}

func TestLimitValidation(t *testing.T) {
	resources, err := Meta()
	if err != nil {
		t.Fatalf("Meta(): %v", err)
	}
	m := meta.NewMeta(meta.Config{}, resources)
	metaGet := m.Must(routes.SuggestionsPath, language.English, nil)
	h := &handler{meta: m}

	t.Run("absent limit returns default", func(t *testing.T) {
		got, err := metaGet.QueryInt(url.Values{}, "limit")
		if err != nil || got != limitDefault {
			t.Fatalf("QueryInt(absent limit) = (%d, %v), want (%d, nil)", got, err, limitDefault)
		}
	})

	t.Run("valid limit returns parsed int64", func(t *testing.T) {
		got, err := metaGet.QueryInt(url.Values{"limit": {"25"}}, "limit")
		if err != nil || got != 25 {
			t.Fatalf("QueryInt(25) = (%d, %v), want (25, nil)", got, err)
		}
	})

	invalidCases := []struct {
		name     string
		raw      string
		wantCode errs.Code
	}{
		{name: "empty", raw: "", wantCode: errs.CodeType},
		{name: "non-int", raw: "abc", wantCode: errs.CodeType},
		{name: "below minimum", raw: "0", wantCode: errs.CodeMinimum},
		{name: "above maximum", raw: "101", wantCode: errs.CodeMaximum},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			q := url.Values{"limit": {tc.raw}}
			_, err := metaGet.QueryInt(q, "limit")
			coded, ok := errors.AsType[*errs.Coded](err)
			if !ok {
				t.Fatalf("QueryInt(%q) error = %T, want *errs.Coded", tc.raw, err)
			}
			fieldErr := mapLimitError(language.English, *coded)
			if fieldErr.Name != "limit" || fieldErr.Code != tc.wantCode || fieldErr.Reason == "" {
				t.Errorf("mapLimitError(%q) = %+v, want name=limit code=%q non-empty reason", tc.raw, fieldErr, tc.wantCode)
			}

			req := httptest.NewRequest(http.MethodGet, "/suggestions?"+q.Encode(), nil)
			req.Header.Set("Accept", "application/linkset+json, application/problem+json")
			rec := httptest.NewRecorder()
			h.suggest(rec, req)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Errorf("GET /suggestions?%s status = %d, want %d", q.Encode(), rec.Code, http.StatusUnprocessableEntity)
			}
		})
	}

	t.Run("present empty source returns 422", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/suggestions?source=", nil)
		req.Header.Set("Accept", "application/linkset+json, application/problem+json")
		rec := httptest.NewRecorder()
		h.suggest(rec, req)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("GET /suggestions?source= status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
		}
	})
}

func setupSuggestionsTestMux(t *testing.T) (http.Handler, *catalog.Service, store.Read) {
	t.Helper()

	origin, err := url.Parse("http://localhost:8080")
	if err != nil {
		t.Fatalf("parse origin: %v", err)
	}
	routes.InitOrigin(origin)

	dbPath := filepath.Join(t.TempDir(), "test.db")
	rw, err := store.GetReadWrite(dbPath)
	if err != nil {
		t.Fatalf("GetReadWrite: %v", err)
	}
	t.Cleanup(func() { rw.Close() })

	ro, err := store.GetRead(dbPath)
	if err != nil {
		t.Fatalf("GetRead: %v", err)
	}
	t.Cleanup(func() { ro.Close() })

	service := catalog.NewService(rw, ro, progress.NewBroker(), make(chan int64, 10))

	baseTemplates, err := ui.NewBaseTemplates()
	if err != nil {
		t.Fatalf("NewBaseTemplates: %v", err)
	}

	metaSuggestions, err := Meta()
	if err != nil {
		t.Fatalf("Meta: %v", err)
	}
	stubGet := meta.Get{Responses: meta.Responses{{Type: mediatype.HTML}}}
	rootRes, err := meta.NewResource(routes.RootPath, nil, i18n.T(i18n.NavigationHome), i18n.T(i18n.HomeMetaDescription), stubGet, nil, meta.ResourceConfig{DocPath: routes.DocsPath.MustJoin("home")})
	if err != nil {
		t.Fatalf("NewResource RootPath: %v", err)
	}
	itemRes, err := meta.NewResource(
		routes.TextsItemPattern,
		map[routepath.Param]schema.Schema{
			routes.TextIDParam: schema.New(schema.Integer).WithMinimum(1),
		},
		i18n.T(i18n.NavigationTextsItem),
		i18n.T(i18n.TextsItemDescription),
		stubGet,
		nil,
		meta.ResourceConfig{DocPath: routes.DocsPath.MustJoin("texts-item")},
	)
	if err != nil {
		t.Fatalf("NewResource TextsItemPattern: %v", err)
	}
	mergedMeta, err := meta.MergeMeta(meta.Config{RootPath: routes.RootPath, SpecsPath: routes.DocsSpecsPath}, metaSuggestions, meta.Resources{
		routes.RootPath:         rootRes,
		routes.TextsItemPattern: itemRes,
	})
	if err != nil {
		t.Fatalf("MergeMeta: %v", err)
	}

	h, err := NewHandler(ro, baseTemplates, mergedMeta)
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	mux := transport.NewMux()
	h.Register(mux)
	return transport.NegotiateLanguage(mux), service, ro
}

func assertErrorHeaders(t *testing.T, h http.Header) {
	t.Helper()
	if got := h.Get("ETag"); got != "" {
		t.Errorf("ETag = %q, want empty on error response", got)
	}
	if got := h.Get("Cache-Control"); got != cache.NoStore.String() {
		t.Errorf("Cache-Control = %q, want %q", got, cache.NoStore.String())
	}
}

type decodedProblem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Errors []struct {
		Name   string `json:"name"`
		Code   string `json:"code"`
		Reason string `json:"reason"`
	} `json:"errors"`
}

func assertProblemJSONDescribedBy(t *testing.T, rec *httptest.ResponseRecorder, wantSchema string) decodedProblem {
	t.Helper()
	if got := rec.Header().Get("Content-Type"); got != mediatype.ProblemJSON.String() {
		t.Errorf("Content-Type = %q, want %q", got, mediatype.ProblemJSON.String())
	}
	link := rec.Header().Get("Link")
	if !strings.Contains(link, `rel="describedby"`) || !strings.Contains(link, wantSchema) {
		t.Errorf("Link = %q, want describedby %q", link, wantSchema)
	}
	var p decodedProblem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("unmarshal Problem: %v (body=%q)", err, rec.Body.String())
	}
	return p
}

func assertSuggestionsHTMLChrome(t *testing.T, body string, wantBanner bool) {
	t.Helper()
	if count := strings.Count(body, "<h1"); count != 1 {
		t.Errorf("HTML has %d <h1> elements, want 1", count)
	}
	wantBannerCount := 0
	if wantBanner {
		wantBannerCount = 1
	}
	if count := strings.Count(body, `class="banner"`); count != wantBannerCount {
		t.Errorf("HTML has %d .banner elements, want %d", count, wantBannerCount)
	}
}

func TestSuggestResponses(t *testing.T) {
	t.Run("422 query errors across ProblemJSON, HTML, and TextPlain", func(t *testing.T) {
		handler, _, _ := setupSuggestionsTestMux(t)

		for _, tc := range []struct {
			name       string
			target     string
			wantField  string
			wantPrefix string
		}{
			{
				name:       "limit=0",
				target:     "/suggestions?limit=0",
				wantField:  "limit",
				wantPrefix: i18n.Translate(language.English, i18n.SuggestionsLimitError),
			},
			{
				name:       "source=bad",
				target:     "/suggestions?source=bad",
				wantField:  "source",
				wantPrefix: i18n.Translate(language.English, i18n.SuggestionsFilterTextError),
			},
			{
				name:       "source not found",
				target:     "/suggestions?source=/texts/9999",
				wantField:  "source",
				wantPrefix: i18n.Translate(language.English, i18n.SuggestionsFilterTextError),
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				reqJSON := httptest.NewRequest(http.MethodGet, tc.target, nil)
				reqJSON.Header.Set("Accept", "application/linkset+json, application/problem+json")
				recJSON := httptest.NewRecorder()
				handler.ServeHTTP(recJSON, reqJSON)
				if recJSON.Code != http.StatusUnprocessableEntity {
					t.Fatalf("ProblemJSON status = %d, want %d", recJSON.Code, http.StatusUnprocessableEntity)
				}
				assertErrorHeaders(t, recJSON.Header())
				p := assertProblemJSONDescribedBy(t, recJSON, transport.ProblemErrorsPath.String())
				if len(p.Errors) != 1 || p.Errors[0].Name != tc.wantField {
					t.Errorf("Problem errors = %+v, want single error for %q", p.Errors, tc.wantField)
				} else if strings.Contains(p.Errors[0].Reason, tc.wantPrefix) {
					t.Errorf("Problem errors[0].Reason = %q should not duplicate prefix %q", p.Errors[0].Reason, tc.wantPrefix)
				}
				if p.Detail != tc.wantPrefix {
					t.Errorf("Problem detail = %q, want %q", p.Detail, tc.wantPrefix)
				}

				reqHTML := httptest.NewRequest(http.MethodGet, tc.target, nil)
				reqHTML.Header.Set("Accept", mediatype.HTML.String())
				recHTML := httptest.NewRecorder()
				handler.ServeHTTP(recHTML, reqHTML)
				if recHTML.Code != http.StatusUnprocessableEntity {
					t.Fatalf("HTML status = %d, want %d", recHTML.Code, http.StatusUnprocessableEntity)
				}
				assertErrorHeaders(t, recHTML.Header())
				body := recHTML.Body.String()
				assertSuggestionsHTMLChrome(t, body, false)
				if !strings.Contains(body, `id="error-summary"`) || strings.Contains(body, `id="error-summary" aria-labelledby="error-heading" tabindex="-1" hidden`) {
					t.Errorf("HTML #error-summary should be visible: %s", body)
				}
				if !strings.Contains(body, ">Error: ") {
					t.Errorf("HTML <title> missing Error: prefix: %s", body)
				}
				if count := strings.Count(body, tc.wantPrefix); count != 1 {
					t.Errorf("HTML count of prefix %q = %d, want 1", tc.wantPrefix, count)
				}

				reqText := httptest.NewRequest(http.MethodGet, tc.target, nil)
				reqText.Header.Set("Accept", "application/linkset+json, text/plain")
				recText := httptest.NewRecorder()
				handler.ServeHTTP(recText, reqText)
				if recText.Code != http.StatusUnprocessableEntity {
					t.Fatalf("TextPlain status = %d, want %d", recText.Code, http.StatusUnprocessableEntity)
				}
				assertErrorHeaders(t, recText.Header())
				if got := recText.Header().Get("Content-Type"); got != mediatype.TextPlain.String() {
					t.Errorf("TextPlain Content-Type = %q, want %q", got, mediatype.TextPlain.String())
				}
				if strings.TrimSpace(recText.Body.String()) == "" {
					t.Errorf("TextPlain body is empty")
				}
				if count := strings.Count(recText.Body.String(), tc.wantPrefix); count != 1 {
					t.Errorf("TextPlain count of prefix %q = %d, want 1 (body=%q)", tc.wantPrefix, count, recText.Body.String())
				}
			})
		}
	})

	t.Run("409 conflict for non-completed text across ProblemJSON and HTML", func(t *testing.T) {
		handler, service, _ := setupSuggestionsTestMux(t)

		label, codedErr := constraints.ParseLabel("PendingDoc")
		if codedErr != nil {
			t.Fatalf("ParseLabel: %v", codedErr)
		}
		contents, codedErr := catalog.ParseSourceContents([]byte("hello world again"))
		if codedErr != nil {
			t.Fatalf("ParseSourceContents: %v", codedErr)
		}
		_, docID, err := service.CreateDocument(label, constraints.DeriveSafeFilename("PendingDoc"), contents)
		if err != nil {
			t.Fatalf("CreateDocument: %v", err)
		}

		target := fmt.Sprintf("/suggestions?source=/texts/%d", docID)

		reqJSON := httptest.NewRequest(http.MethodGet, target, nil)
		reqJSON.Header.Set("Accept", "application/linkset+json, application/problem+json")
		recJSON := httptest.NewRecorder()
		handler.ServeHTTP(recJSON, reqJSON)
		if recJSON.Code != http.StatusConflict {
			t.Fatalf("ProblemJSON status = %d, want %d", recJSON.Code, http.StatusConflict)
		}
		assertErrorHeaders(t, recJSON.Header())
		wantPrefix := i18n.Translate(language.English, i18n.SuggestionsFilterTextError)
		p := assertProblemJSONDescribedBy(t, recJSON, transport.ProblemErrorsPath.String())
		if len(p.Errors) != 1 || p.Errors[0].Name != "source" || p.Errors[0].Code != string(errs.CodeConflict) {
			t.Errorf("Problem errors = %+v, want conflict error on source", p.Errors)
		} else if strings.Contains(p.Errors[0].Reason, wantPrefix) {
			t.Errorf("Problem errors[0].Reason = %q should not duplicate prefix %q", p.Errors[0].Reason, wantPrefix)
		}
		if p.Detail != wantPrefix {
			t.Errorf("Problem detail = %q, want %q", p.Detail, wantPrefix)
		}

		reqHTML := httptest.NewRequest(http.MethodGet, target, nil)
		reqHTML.Header.Set("Accept", mediatype.HTML.String())
		recHTML := httptest.NewRecorder()
		handler.ServeHTTP(recHTML, reqHTML)
		if recHTML.Code != http.StatusConflict {
			t.Fatalf("HTML status = %d, want %d", recHTML.Code, http.StatusConflict)
		}
		assertErrorHeaders(t, recHTML.Header())
		body := recHTML.Body.String()
		assertSuggestionsHTMLChrome(t, body, false)
		if strings.Contains(body, `id="error-summary" aria-labelledby="error-heading" tabindex="-1" hidden`) {
			t.Errorf("HTML #error-summary should be visible")
		}
		if count := strings.Count(body, wantPrefix); count != 1 {
			t.Errorf("HTML count of prefix %q = %d, want 1", wantPrefix, count)
		}

		reqText := httptest.NewRequest(http.MethodGet, target, nil)
		reqText.Header.Set("Accept", "application/linkset+json, text/plain")
		recText := httptest.NewRecorder()
		handler.ServeHTTP(recText, reqText)
		if recText.Code != http.StatusConflict {
			t.Fatalf("TextPlain status = %d, want %d", recText.Code, http.StatusConflict)
		}
		assertErrorHeaders(t, recText.Header())
		if count := strings.Count(recText.Body.String(), wantPrefix); count != 1 {
			t.Errorf("TextPlain count of prefix %q = %d, want 1 (body=%q)", wantPrefix, count, recText.Body.String())
		}
	})

	t.Run("500 internal error across ProblemJSON and HTML", func(t *testing.T) {
		handler, _, ro := setupSuggestionsTestMux(t)
		if err := ro.Close(); err != nil {
			t.Fatalf("close read db: %v", err)
		}

		reqJSON := httptest.NewRequest(http.MethodGet, "/suggestions", nil)
		reqJSON.Header.Set("Accept", "application/linkset+json, application/problem+json")
		recJSON := httptest.NewRecorder()
		handler.ServeHTTP(recJSON, reqJSON)
		if recJSON.Code != http.StatusInternalServerError {
			t.Fatalf("ProblemJSON status = %d, want %d", recJSON.Code, http.StatusInternalServerError)
		}
		assertErrorHeaders(t, recJSON.Header())
		p := assertProblemJSONDescribedBy(t, recJSON, transport.ProblemGenericPath.String())
		if p.Detail == "" {
			t.Errorf("ProblemJSON detail is empty")
		}

		reqHTML := httptest.NewRequest(http.MethodGet, "/suggestions", nil)
		reqHTML.Header.Set("Accept", mediatype.HTML.String())
		recHTML := httptest.NewRecorder()
		handler.ServeHTTP(recHTML, reqHTML)
		if recHTML.Code != http.StatusInternalServerError {
			t.Fatalf("HTML status = %d, want %d", recHTML.Code, http.StatusInternalServerError)
		}
		assertErrorHeaders(t, recHTML.Header())
		body := recHTML.Body.String()
		assertSuggestionsHTMLChrome(t, body, true)
		if !strings.Contains(body, `data-type="error"`) {
			t.Errorf("HTML missing data-type=\"error\" banner: %s", body)
		}
		if !strings.Contains(body, ">Error: ") {
			t.Errorf("HTML <title> missing Error: prefix: %s", body)
		}
	})

	t.Run("200 no-texts-yet renders info banner linking to /texts/new", func(t *testing.T) {
		handler, _, _ := setupSuggestionsTestMux(t)

		req := httptest.NewRequest(http.MethodGet, "/suggestions", nil)
		req.Header.Set("Accept", mediatype.HTML.String())
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		body := rec.Body.String()
		assertSuggestionsHTMLChrome(t, body, true)
		if !strings.Contains(body, `data-type="info"`) {
			t.Errorf("HTML missing data-type=\"info\" banner: %s", body)
		}
		if !strings.Contains(body, `href="/texts/new"`) {
			t.Errorf("HTML info banner missing /texts/new link: %s", body)
		}
	})

	t.Run("304 If-None-Match returns empty body without Content-Type or Content-Language", func(t *testing.T) {
		handler, _, _ := setupSuggestionsTestMux(t)

		req200 := httptest.NewRequest(http.MethodGet, "/suggestions?text=zzzzz", nil)
		req200.Header.Set("Accept", mediatype.HTML.String())
		rec200 := httptest.NewRecorder()
		handler.ServeHTTP(rec200, req200)
		if rec200.Code != http.StatusOK {
			t.Fatalf("GET status = %d, want %d", rec200.Code, http.StatusOK)
		}
		etag := rec200.Header().Get("ETag")
		if etag == "" {
			t.Fatalf("GET missing ETag")
		}

		req304 := httptest.NewRequest(http.MethodGet, "/suggestions?text=zzzzz", nil)
		req304.Header.Set("Accept", mediatype.HTML.String())
		req304.Header.Set("If-None-Match", etag)
		rec304 := httptest.NewRecorder()
		handler.ServeHTTP(rec304, req304)
		if rec304.Code != http.StatusNotModified {
			t.Fatalf("status = %d, want %d", rec304.Code, http.StatusNotModified)
		}
		if rec304.Body.Len() != 0 {
			t.Errorf("body len = %d, want 0", rec304.Body.Len())
		}
		if got := rec304.Header().Get("Content-Type"); got != "" {
			t.Errorf("Content-Type = %q, want empty on 304", got)
		}
		if got := rec304.Header().Get("Content-Language"); got != "" {
			t.Errorf("Content-Language = %q, want empty on 304", got)
		}
		if link := rec304.Header().Get("Link"); link == "" {
			t.Errorf("304 missing Link header")
		}
		if etag := rec304.Header().Get("ETag"); etag == "" {
			t.Errorf("304 missing ETag header")
		}
		if cc := rec304.Header().Get("Cache-Control"); cc == "" {
			t.Errorf("304 missing Cache-Control header")
		}
		if vary := rec304.Header().Get("Vary"); !strings.Contains(vary, "Accept") {
			t.Errorf("304 Vary = %q, want Accept included", vary)
		}
	})

	t.Run("unfiltered ETag varies by Accept and Accept-Language, and Linkset/LinksetJSON 200 include Link header", func(t *testing.T) {
		handler, _, _ := setupSuggestionsTestMux(t)

		get := func(accept, lang string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodGet, "/suggestions?text=zzzzz", nil)
			req.Header.Set("Accept", accept)
			req.Header.Set("Accept-Language", lang)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET Accept=%s Lang=%s status = %d, want %d", accept, lang, rec.Code, http.StatusOK)
			}
			return rec
		}

		recHTML := get(mediatype.HTML.String(), "en")
		if strings.Contains(recHTML.Body.String(), `id="error-summary"`) || strings.Contains(recHTML.Body.String(), `class="banner"`) {
			t.Errorf("normal suggestions HTML unexpectedly rendered #error-summary or .banner")
		}
		recJSON := get(mediatype.LinksetJSON.String(), "en")
		recLinkset := get(mediatype.Linkset.String(), "en")
		recHTMLDe := get(mediatype.HTML.String(), "de")

		etagHTML := recHTML.Header().Get("ETag")
		etagJSON := recJSON.Header().Get("ETag")
		etagHTMLDe := recHTMLDe.Header().Get("ETag")
		if etagHTML == "" || etagJSON == "" || etagHTMLDe == "" {
			t.Fatalf("missing ETag(s): html=%q json=%q de=%q", etagHTML, etagJSON, etagHTMLDe)
		}
		if etagHTML == etagJSON {
			t.Errorf("ETag collided across Accept types: %q", etagHTML)
		}
		if etagHTML == etagHTMLDe {
			t.Errorf("ETag collided across Accept-Language: %q", etagHTML)
		}

		for _, tc := range []struct {
			name string
			rec  *httptest.ResponseRecorder
		}{
			{"LinksetJSON", recJSON},
			{"Linkset", recLinkset},
		} {
			link := tc.rec.Header().Get("Link")
			if !strings.Contains(link, `rel="self"`) || !strings.Contains(link, `rel="up"`) || !strings.Contains(link, `rel="describedby"`) {
				t.Errorf("%s 200 Link = %q, want self, up, describedby", tc.name, link)
			}
			if strings.Contains(link, `rel="item"`) {
				t.Errorf("%s 200 Link = %q, unexpectedly contains item links", tc.name, link)
			}
		}
	})

	t.Run("LinksetJSON 200 caps Link header to DefaultMaxHeaderBytes on long text query", func(t *testing.T) {
		handler, _, _ := setupSuggestionsTestMux(t)
		longText := strings.Repeat("word", 1500)
		req := httptest.NewRequest(http.MethodGet, "/suggestions?text="+longText, nil)
		req.Header.Set("Accept", mediatype.LinksetJSON.String())
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if link := rec.Header().Get("Link"); len(link) > weblinking.DefaultMaxHeaderBytes {
			t.Errorf("Link header length = %d, want <= %d", len(link), weblinking.DefaultMaxHeaderBytes)
		}
	})
}
