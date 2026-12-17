package texts

import (
	"bytes"
	"customcomplete/internal/cache"
	"customcomplete/internal/catalog"
	"customcomplete/internal/conditional"
	"customcomplete/internal/constraints"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/progress"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"customcomplete/internal/store"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/language"
)

func setupTextsTestMux(t *testing.T) (http.Handler, catalog.DocumentID, catalog.Document, store.ReadWrite) {
	t.Helper()

	origin, err := url.Parse("http://localhost:8080")
	if err != nil {
		t.Fatalf("parse origin: %v", err)
	}
	weblinking.Init(origin)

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

	jobs := make(chan int64, 10)
	service := catalog.NewService(rw, ro, progress.NewBroker(), jobs)

	label, codedErr := constraints.ParseLabel("Hamlet")
	if codedErr != nil {
		t.Fatalf("ParseLabel: %v", codedErr)
	}
	contents, codedErr := catalog.ParseSourceContents([]byte("To be or not to be, that is the question."))
	if codedErr != nil {
		t.Fatalf("ParseSourceContents: %v", codedErr)
	}
	doc, docID, err := service.CreateDocument(label, constraints.DeriveSafeFilename("Hamlet"), contents)
	if err != nil {
		t.Fatalf("CreateDocument: %v", err)
	}

	baseTemplates, err := ui.NewBaseTemplates()
	if err != nil {
		t.Fatalf("NewBaseTemplates: %v", err)
	}

	metaTexts, err := Meta()
	if err != nil {
		t.Fatalf("Meta: %v", err)
	}
	stubGet := meta.Get{Responses: meta.Responses{{Type: mediatypes.HTML}}}
	suggGet := meta.Get{
		Responses: meta.Responses{{Type: mediatypes.HTML}},
		QueryParams: []meta.QueryParam{
			{
				Name:        "source",
				Schema:      schema.From(httpath.Path{}),
				Description: i18n.T(i18n.DocsQuerySuggestionsSource),
				Accepts:     []httpath.Pattern{ItemPathPattern},
			},
		},
	}
	rootRes, err := meta.NewResource(routes.RootPath, nil, i18n.T(i18n.NavigationHome), i18n.T(i18n.HomeMetaDescription), stubGet, nil, meta.ResourceConfig{DocPath: routes.DocsPath.Join("home")})
	if err != nil {
		t.Fatalf("NewResource RootPath: %v", err)
	}
	suggRes, err := meta.NewResource(routes.SuggestionsPath, nil, i18n.T(i18n.NavigationSuggestions), i18n.T(i18n.HomeSuggestionsDescription), suggGet, nil, meta.ResourceConfig{DocPath: routes.DocsPath.Join("suggestions")})
	if err != nil {
		t.Fatalf("NewResource SuggestionsPath: %v", err)
	}
	mergedMeta, err := meta.MergeMeta(meta.Config{RootPath: routes.RootPath, SpecsPath: routes.DocsSpecsPath}, metaTexts, meta.Resources{
		routes.RootPath:        rootRes,
		routes.SuggestionsPath: suggRes,
	})
	if err != nil {
		t.Fatalf("MergeMeta: %v", err)
	}

	h, err := NewHandler(service, baseTemplates, mergedMeta)
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	mux := transport.NewMux()
	h.Register(mux)
	return transport.NegotiateLanguage(mux), docID, doc, rw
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
	if got := rec.Header().Get("Content-Type"); got != mediatypes.ProblemJSON.String() {
		t.Errorf("Content-Type = %q, want %q", got, mediatypes.ProblemJSON.String())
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

func assertNoBody304(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusNotModified {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotModified)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body len = %d, want 0", rec.Body.Len())
	}
	if got := rec.Header().Get("Content-Type"); got != "" {
		t.Errorf("Content-Type = %q, want empty on 304", got)
	}
	if got := rec.Header().Get("Content-Language"); got != "" {
		t.Errorf("Content-Language = %q, want empty on 304", got)
	}
}

func TestEditFormGetAndConditional(t *testing.T) {
	mux, docID, doc, _ := setupTextsTestMux(t)
	target := fmt.Sprintf("/texts/%d/edit", docID)

	req := httptest.NewRequest(http.MethodGet, target, nil)
	req.Header.Set("Accept", mediatypes.HTML.String())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want %d", target, rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`<template data-success>`,
		`<template data-error>`,
		`<template data-precondition-list>`,
		`data-type="success"`,
		`data-type="error"`,
		`<li>`,
		`id="source"`,
		`<link href=`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("GET %s HTML missing %q", target, want)
		}
	}
	if strings.Contains(body, "data-replace") {
		t.Errorf("GET %s HTML unexpectedly contains data-replace", target)
	}
	if wantSize := i18n.FormatBytesLocale(doc.Filesize, language.English); !strings.Contains(body, wantSize) {
		t.Errorf("GET %s HTML missing formatted file size %q", target, wantSize)
	}
	if zeroWords := ", " + i18n.Translate(language.English, i18n.CommonCountWordsOther, "0"); strings.Contains(body, zeroWords) {
		t.Errorf("GET %s HTML unexpectedly contains %q for WordCount=0", target, zeroWords)
	}
	if !strings.Contains(body, `id="error-summary"`) {
		t.Errorf("GET %s HTML missing #error-summary", target)
	}
	if beforeForm, _, ok := strings.Cut(body, "<enhanced-form"); !ok || strings.Contains(beforeForm, `class="banner"`) {
		t.Errorf("GET %s HTML unexpectedly contains .banner outside <template>", target)
	}
	if strings.Count(body, "<h1") != 1 {
		t.Errorf("GET %s HTML has %d <h1> elements, want 1", target, strings.Count(body, "<h1"))
	}

	reqCreate := httptest.NewRequest(http.MethodGet, CreateFormPath.String(), nil)
	reqCreate.Header.Set("Accept", mediatypes.HTML.String())
	recCreate := httptest.NewRecorder()
	mux.ServeHTTP(recCreate, reqCreate)
	if recCreate.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want %d", CreateFormPath, recCreate.Code, http.StatusOK)
	}
	createBody := recCreate.Body.String()
	if !strings.Contains(createBody, "<template data-error>") {
		t.Errorf("GET %s HTML missing <template data-error>", CreateFormPath)
	}
	if !strings.Contains(createBody, `id="error-summary"`) {
		t.Errorf("GET %s HTML missing #error-summary", CreateFormPath)
	}
	if beforeForm, _, ok := strings.Cut(createBody, "<enhanced-form"); !ok || strings.Contains(beforeForm, `class="banner"`) {
		t.Errorf("GET %s HTML unexpectedly contains .banner outside <template>", CreateFormPath)
	}
	if strings.Contains(createBody, "data-replace") {
		t.Errorf("GET %s HTML unexpectedly contains data-replace", CreateFormPath)
	}

	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatalf("GET %s missing ETag", target)
	}

	req304 := httptest.NewRequest(http.MethodGet, target, nil)
	req304.Header.Set("Accept", mediatypes.HTML.String())
	req304.Header.Set("If-None-Match", etag)
	rec304 := httptest.NewRecorder()
	mux.ServeHTTP(rec304, req304)
	assertNoBody304(t, rec304)
}

func TestFileAndStatusGet(t *testing.T) {
	mux, docID, _, _ := setupTextsTestMux(t)

	fileTarget := fmt.Sprintf("/texts/%d/file", docID)
	reqFile := httptest.NewRequest(http.MethodGet, fileTarget, nil)
	reqFile.Header.Set("Accept", mediatypes.TextPlain.String())
	recFile := httptest.NewRecorder()
	mux.ServeHTTP(recFile, reqFile)
	if recFile.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want %d", fileTarget, recFile.Code, http.StatusOK)
	}
	etag := recFile.Header().Get("ETag")
	if etag == "" {
		t.Fatalf("GET %s missing ETag", fileTarget)
	}

	req304 := httptest.NewRequest(http.MethodGet, fileTarget, nil)
	req304.Header.Set("Accept", mediatypes.TextPlain.String())
	req304.Header.Set("If-None-Match", etag)
	rec304 := httptest.NewRecorder()
	mux.ServeHTTP(rec304, req304)
	assertNoBody304(t, rec304)

	statusTarget := fmt.Sprintf("/texts/%d/status", docID)
	reqStatus := httptest.NewRequest(http.MethodGet, statusTarget, nil)
	reqStatus.Header.Set("Accept", mediatypes.HTML.String())
	recStatus := httptest.NewRecorder()
	mux.ServeHTTP(recStatus, reqStatus)
	if recStatus.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want %d", statusTarget, recStatus.Code, http.StatusOK)
	}
	statusBody := recStatus.Body.String()
	if strings.Count(statusBody, "<h1") != 1 {
		t.Errorf("GET %s HTML has %d <h1> elements, want 1", statusTarget, strings.Count(statusBody, "<h1"))
	}
	if !strings.Contains(statusBody, `<link href=`) {
		t.Errorf("GET %s HTML missing <link> elements in <head>", statusTarget)
	}
	if strings.Contains(statusBody, `id="error-summary"`) {
		t.Errorf("GET %s HTML unexpectedly contains #error-summary", statusTarget)
	}
	if strings.Contains(statusBody, `class="banner"`) {
		t.Errorf("GET %s HTML unexpectedly contains empty .banner", statusTarget)
	}

	reqCol := httptest.NewRequest(http.MethodGet, CollectionPath.String(), nil)
	reqCol.Header.Set("Accept", mediatypes.HTML.String())
	recCol := httptest.NewRecorder()
	mux.ServeHTTP(recCol, reqCol)
	if recCol.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want %d", CollectionPath, recCol.Code, http.StatusOK)
	}
	colBody := recCol.Body.String()
	if strings.Contains(colBody, `id="error-summary"`) {
		t.Errorf("GET %s HTML unexpectedly contains #error-summary", CollectionPath)
	}
	if strings.Contains(colBody, `class="banner"`) {
		t.Errorf("GET %s HTML unexpectedly contains empty .banner", CollectionPath)
	}
}

func TestUpdateErrorResponses(t *testing.T) {
	mux, docID, doc, rw := setupTextsTestMux(t)
	target := fmt.Sprintf("/texts/%d", docID)
	validETag := conditional.ETag(itemETagStrong(doc))

	t.Run("missing If-Match returns 428 ProblemJSON and HTML overwrite form", func(t *testing.T) {
		for _, accept := range []string{mediatypes.ProblemJSON.String(), mediatypes.HTML.String()} {
			req := newMultipartRequest(t, map[string]string{nameField: "Hamlet 2", sourceField: string(keep)}, "", "")
			req.URL.Path = target
			req.Header.Set("Accept", accept)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusPreconditionRequired {
				t.Fatalf("Accept=%s status = %d, want %d (body=%s)", accept, rec.Code, http.StatusPreconditionRequired, rec.Body.String())
			}
			assertErrorHeaders(t, rec.Header())

			if accept == mediatypes.ProblemJSON.String() {
				p := assertProblemJSONDescribedBy(t, rec, transport.ProblemGenericPath.String())
				if want := i18n.Translate(language.English, i18n.TextsUpdatePreconditionRequired); p.Detail != want {
					t.Errorf("detail = %q, want %q", p.Detail, want)
				}
			} else {
				body := rec.Body.String()
				if !strings.Contains(body, `target="_blank"`) {
					t.Errorf("HTML error summary missing target=_blank link: %s", body)
				}
				if !strings.Contains(body, `data-type="warning"`) {
					t.Errorf("HTML form missing overwrite warning button: %s", body)
				}
			}
		}
	})

	t.Run("stale If-Match returns 412", func(t *testing.T) {
		req := newMultipartRequest(t, map[string]string{nameField: "Hamlet 2", sourceField: string(keep)}, "", "")
		req.URL.Path = target
		req.Header.Set("If-Match", `"stale-etag"`)
		req.Header.Set("Accept", mediatypes.ProblemJSON.String())
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusPreconditionFailed {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusPreconditionFailed)
		}
		assertErrorHeaders(t, rec.Header())
		p := assertProblemJSONDescribedBy(t, rec, transport.ProblemGenericPath.String())
		if want := i18n.Translate(language.English, i18n.TextsUpdatePreconditionFailed); p.Detail != want {
			t.Errorf("detail = %q, want %q", p.Detail, want)
		}
		if link := rec.Header().Get("Link"); !strings.Contains(link, fmt.Sprintf(`<%s>; rel="about"`, target)) {
			t.Errorf("412 Link = %q, want <%s>; rel=\"about\"", link, target)
		}
	})

	t.Run("invalid fields with valid If-Match returns 422 ProblemJSON and HTML summary", func(t *testing.T) {
		for _, accept := range []string{mediatypes.ProblemJSON.String(), mediatypes.HTML.String()} {
			req := newMultipartRequest(t, map[string]string{nameField: "   ", sourceField: string(keep)}, "", "")
			req.URL.Path = target
			req.Header.Set("If-Match", validETag)
			req.Header.Set("Accept", accept)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("Accept=%s status = %d, want %d (body=%s)", accept, rec.Code, http.StatusUnprocessableEntity, rec.Body.String())
			}
			assertErrorHeaders(t, rec.Header())
			if link := rec.Header().Get("Link"); !strings.Contains(link, fmt.Sprintf(`<%s>; rel="about"`, target)) {
				t.Errorf("422 Accept=%s Link = %q, want <%s>; rel=\"about\"", accept, link, target)
			}

			if accept == mediatypes.ProblemJSON.String() {
				p := assertProblemJSONDescribedBy(t, rec, transport.ProblemErrorsPath.String())
				if len(p.Errors) == 0 || p.Errors[0].Name != nameField {
					t.Errorf("errors = %#v, want name field error", p.Errors)
				}
			} else {
				if !strings.Contains(rec.Body.String(), `href="#name"`) {
					t.Errorf("HTML error summary missing #name anchor: %s", rec.Body.String())
				}
			}
		}
	})

	t.Run("service failure returns 500 and rerenders edit form with error banner", func(t *testing.T) {
		if err := rw.Close(); err != nil {
			t.Fatalf("close rw: %v", err)
		}
		for _, accept := range []string{mediatypes.ProblemJSON.String(), mediatypes.HTML.String()} {
			req := newMultipartRequest(t, map[string]string{nameField: "Hamlet 2", sourceField: string(keep)}, "", "")
			req.URL.Path = target
			req.Header.Set("If-Match", validETag)
			req.Header.Set("Accept", accept)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("Accept=%s status = %d, want %d (body=%s)", accept, rec.Code, http.StatusInternalServerError, rec.Body.String())
			}
			assertErrorHeaders(t, rec.Header())
			if link := rec.Header().Get("Link"); !strings.Contains(link, `</texts>; rel="collection"`) {
				t.Errorf("500 Accept=%s Link = %q, want </texts>; rel=\"collection\"", accept, link)
			}

			if accept == mediatypes.ProblemJSON.String() {
				p := assertProblemJSONDescribedBy(t, rec, transport.ProblemGenericPath.String())
				if p.Detail != i18n.Translate(language.English, i18n.TextsUpdateError) {
					t.Errorf("detail = %q, want %q", p.Detail, i18n.Translate(language.English, i18n.TextsUpdateError))
				}
			} else {
				body := rec.Body.String()
				if !strings.Contains(body, `class="banner" tabindex="-1" data-type="error"`) {
					t.Errorf("HTML response missing error banner: %s", body)
				}
				if !strings.Contains(body, `<form method="post" action="`+target+`"`) {
					t.Errorf("HTML response missing edit form: %s", body)
				}
				for _, want := range []string{
					string(doc.Name),
					string(doc.Filename),
					i18n.FormatBytesLocale(doc.Filesize, language.English),
					html.EscapeString(validETag),
				} {
					if !strings.Contains(body, want) {
						t.Errorf("HTML 500 edit form missing preserved %q: %s", want, body)
					}
				}
			}
		}
	})
}

func TestPatchAndReplaceFileErrorResponses(t *testing.T) {
	mux, docID, doc, _ := setupTextsTestMux(t)
	patchTarget := fmt.Sprintf("/texts/%d", docID)
	fileTarget := fmt.Sprintf("/texts/%d/file", docID)
	validItemETag := conditional.ETag(itemETagStrong(doc))
	validFileETag := conditional.ETag(conditional.GetEtagStrongLiteral(string(doc.Hash)))

	t.Run("PATCH 428, 412, 422", func(t *testing.T) {
		cases := []struct {
			name       string
			ifMatch    string
			body       string
			wantStatus int
			wantSchema string
			wantDetail string
		}{
			{"missing If-Match", "", `{"name":"X"}`, http.StatusPreconditionRequired, transport.ProblemGenericPath.String(), i18n.Translate(language.English, i18n.TextsUpdatePreconditionRequired)},
			{"stale If-Match", `"stale"`, `{"name":"X"}`, http.StatusPreconditionFailed, transport.ProblemGenericPath.String(), i18n.Translate(language.English, i18n.TextsUpdatePreconditionFailed)},
			{"invalid name", validItemETag, `{"name":""}`, http.StatusUnprocessableEntity, transport.ProblemErrorsPath.String(), ""},
		}
		for _, tc := range cases {
			for _, accept := range []string{mediatypes.ProblemJSON.String(), mediatypes.HTML.String()} {
				req := httptest.NewRequest(http.MethodPatch, patchTarget, strings.NewReader(tc.body))
				req.Header.Set("Content-Type", mediatypes.MergePatchJSON.String())
				req.Header.Set("Accept", accept)
				if tc.ifMatch != "" {
					req.Header.Set("If-Match", tc.ifMatch)
				}
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)

				if rec.Code != tc.wantStatus {
					t.Fatalf("%s Accept=%s status = %d, want %d", tc.name, accept, rec.Code, tc.wantStatus)
				}
				assertErrorHeaders(t, rec.Header())
				if link := rec.Header().Get("Link"); !strings.Contains(link, fmt.Sprintf(`<%s>; rel="about"`, patchTarget)) {
					t.Errorf("PATCH %s Accept=%s Link = %q, want <%s>; rel=\"about\"", tc.name, accept, link, patchTarget)
				}
				if accept == mediatypes.ProblemJSON.String() {
					p := assertProblemJSONDescribedBy(t, rec, tc.wantSchema)
					if tc.wantDetail != "" && p.Detail != tc.wantDetail {
						t.Errorf("PATCH %s detail = %q, want %q", tc.name, p.Detail, tc.wantDetail)
					}
				} else if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
					t.Errorf("Content-Type = %q, want text/html", rec.Header().Get("Content-Type"))
				}
			}
		}
	})

	t.Run("PUT file 428, 412, 422", func(t *testing.T) {
		cases := []struct {
			name       string
			ifMatch    string
			body       string
			wantStatus int
			wantSchema string
			wantDetail string
		}{
			{"missing If-Match", "", "hello world", http.StatusPreconditionRequired, transport.ProblemGenericPath.String(), i18n.Translate(language.English, i18n.TextsUpdatePreconditionRequired)},
			{"stale If-Match", `"stale"`, "hello world", http.StatusPreconditionFailed, transport.ProblemGenericPath.String(), i18n.Translate(language.English, i18n.TextsUpdatePreconditionFailed)},
			{"too few words", validFileETag, "one", http.StatusUnprocessableEntity, transport.ProblemErrorsPath.String(), ""},
		}
		for _, tc := range cases {
			for _, accept := range []string{mediatypes.ProblemJSON.String(), mediatypes.HTML.String()} {
				req := httptest.NewRequest(http.MethodPut, fileTarget, bytes.NewBufferString(tc.body))
				req.Header.Set("Content-Type", mediatypes.TextPlain.String())
				req.Header.Set("Accept", accept)
				if tc.ifMatch != "" {
					req.Header.Set("If-Match", tc.ifMatch)
				}
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)

				if rec.Code != tc.wantStatus {
					t.Fatalf("%s Accept=%s status = %d, want %d", tc.name, accept, rec.Code, tc.wantStatus)
				}
				assertErrorHeaders(t, rec.Header())
				if link := rec.Header().Get("Link"); !strings.Contains(link, fmt.Sprintf(`<%s>; rel="up"`, patchTarget)) {
					t.Errorf("PUT %s Accept=%s Link = %q, want <%s>; rel=\"up\"", tc.name, accept, link, patchTarget)
				}
				if accept == mediatypes.ProblemJSON.String() {
					p := assertProblemJSONDescribedBy(t, rec, tc.wantSchema)
					if tc.wantDetail != "" && p.Detail != tc.wantDetail {
						t.Errorf("PUT %s detail = %q, want %q", tc.name, p.Detail, tc.wantDetail)
					}
				} else if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
					t.Errorf("Content-Type = %q, want text/html", rec.Header().Get("Content-Type"))
				}
			}
		}
	})
}

func TestDeletePreconditionResponses(t *testing.T) {
	mux, docID, _, _ := setupTextsTestMux(t)
	itemTarget := fmt.Sprintf("/texts/%d", docID)
	deleteFormTarget := fmt.Sprintf("/texts/%d/delete", docID)

	t.Run("DELETE non-navigation 428 and 412 across ProblemJSON and HTML", func(t *testing.T) {
		cases := []struct {
			name       string
			ifMatch    string
			wantStatus int
			wantDetail string
			wantHTML   string
		}{
			{
				name:       "missing If-Match",
				ifMatch:    "",
				wantStatus: http.StatusPreconditionRequired,
				wantDetail: i18n.Translate(language.English, i18n.TextsDeletePreconditionRequired),
				wantHTML:   i18n.Translate(language.English, i18n.TextsDeleteNoPrecondition),
			},
			{
				name:       "stale If-Match",
				ifMatch:    `"stale"`,
				wantStatus: http.StatusPreconditionFailed,
				wantDetail: i18n.Translate(language.English, i18n.TextsDeletePreconditionFailed),
				wantHTML:   i18n.Translate(language.English, i18n.TextsDeletePrecondition),
			},
		}

		for _, tc := range cases {
			for _, accept := range []string{mediatypes.ProblemJSON.String(), mediatypes.HTML.String()} {
				req := httptest.NewRequest(http.MethodDelete, itemTarget, nil)
				req.Header.Set("Accept", accept)
				if tc.ifMatch != "" {
					req.Header.Set("If-Match", tc.ifMatch)
				}
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)

				if rec.Code != tc.wantStatus {
					t.Fatalf("%s Accept=%s status = %d, want %d", tc.name, accept, rec.Code, tc.wantStatus)
				}
				assertErrorHeaders(t, rec.Header())
				if link := rec.Header().Get("Link"); !strings.Contains(link, fmt.Sprintf(`<%s>; rel="about"`, itemTarget)) {
					t.Errorf("DELETE %s Accept=%s Link = %q, want <%s>; rel=\"about\"", tc.name, accept, link, itemTarget)
				}

				if accept == mediatypes.ProblemJSON.String() {
					p := assertProblemJSONDescribedBy(t, rec, transport.ProblemGenericPath.String())
					if p.Detail != tc.wantDetail {
						t.Errorf("detail = %q, want %q", p.Detail, tc.wantDetail)
					}
				} else {
					if !strings.Contains(rec.Body.String(), tc.wantHTML) {
						t.Errorf("HTML missing %q", tc.wantHTML)
					}
				}
			}
		}
	})

	t.Run("POST delete-form full document navigation returns 303 with flash cookie", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			formIf     string
			wantCookie flashName
		}{
			{"missing form If-Match", "", flashDeleteNoPrecondition},
			{"stale form If-Match", `"stale"`, flashDeletePreconditionFailed},
		} {
			form := url.Values{}
			if tc.formIf != "" {
				form.Set(formFieldIfMatch, tc.formIf)
			}
			req := httptest.NewRequest(http.MethodPost, deleteFormTarget, strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", mediatypes.URLEncoded.String())
			req.Header.Set("Accept", mediatypes.HTML.String())
			req.Header.Set("Sec-Fetch-Dest", "document")
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusSeeOther {
				t.Fatalf("%s status = %d, want %d", tc.name, rec.Code, http.StatusSeeOther)
			}
			if got := rec.Header().Get("Location"); got != itemTarget {
				t.Errorf("Location = %q, want %q", got, itemTarget)
			}
			var found bool
			for _, c := range rec.Result().Cookies() {
				if c.Name == string(tc.wantCookie) {
					found = true
				}
			}
			if !found {
				t.Errorf("missing flash cookie %q in %v", tc.wantCookie, rec.Result().Cookies())
			}
		}
	})
}

func TestIfMatchValues(t *testing.T) {
	t.Run("header only", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/texts/1", nil)
		req.Header.Set("If-Match", `"h1"`)
		if got := ifMatchValues(req); !slices.Equal(got, []string{`"h1"`}) {
			t.Errorf("ifMatchValues = %v, want [\"h1\"]", got)
		}
	})

	t.Run("multiple header values", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/texts/1", nil)
		req.Header.Add("If-Match", `"h1"`)
		req.Header.Add("If-Match", `"h2"`)
		if got := ifMatchValues(req); !slices.Equal(got, []string{`"h1"`, `"h2"`}) {
			t.Errorf("ifMatchValues = %v, want [\"h1\" \"h2\"]", got)
		}
	})

	t.Run("form field only", func(t *testing.T) {
		form := url.Values{formFieldIfMatch: {`"f1"`}}
		req := httptest.NewRequest(http.MethodPost, "/texts/1", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", mediatypes.URLEncoded.String())
		if got := ifMatchValues(req); !slices.Equal(got, []string{`"f1"`}) {
			t.Errorf("ifMatchValues = %v, want [\"f1\"]", got)
		}
	})

	t.Run("header takes precedence over form field", func(t *testing.T) {
		form := url.Values{formFieldIfMatch: {`"f1"`}}
		req := httptest.NewRequest(http.MethodPost, "/texts/1", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", mediatypes.URLEncoded.String())
		req.Header.Set("If-Match", `"h1"`)
		if got := ifMatchValues(req); !slices.Equal(got, []string{`"h1"`}) {
			t.Errorf("ifMatchValues = %v, want [\"h1\"]", got)
		}
	})

	t.Run("neither header nor form field", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/texts/1", nil)
		if got := ifMatchValues(req); got != nil {
			t.Errorf("ifMatchValues = %v, want nil", got)
		}
	})

	t.Run("empty or whitespace header falls back to form field or nil", func(t *testing.T) {
		form := url.Values{formFieldIfMatch: {`"f1"`}}
		reqWithForm := httptest.NewRequest(http.MethodPost, "/texts/1", strings.NewReader(form.Encode()))
		reqWithForm.Header.Set("Content-Type", mediatypes.URLEncoded.String())
		reqWithForm.Header.Set("If-Match", "   ")
		if got := ifMatchValues(reqWithForm); !slices.Equal(got, []string{`"f1"`}) {
			t.Errorf("ifMatchValues with whitespace header = %v, want [\"f1\"]", got)
		}

		reqEmpty := httptest.NewRequest(http.MethodPost, "/texts/1", nil)
		reqEmpty.Header.Set("If-Match", "")
		if got := ifMatchValues(reqEmpty); got != nil {
			t.Errorf("ifMatchValues with empty header and no form = %v, want nil", got)
		}
	})
}

func TestDeletePostEdgeCases(t *testing.T) {
	t.Run("POST delete with If-Match header and empty body succeeds with 204", func(t *testing.T) {
		mux, docID, doc, _ := setupTextsTestMux(t)
		deleteTarget := fmt.Sprintf("/texts/%d/delete", docID)
		validETag := conditional.ETag(itemETagStrong(doc))

		req := httptest.NewRequest(http.MethodPost, deleteTarget, nil)
		req.Header.Set("Content-Type", mediatypes.URLEncoded.String())
		req.Header.Set("If-Match", validETag)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusNoContent, rec.Body.String())
		}
	})

	t.Run("POST delete with chunked oversized body returns 413 with and without If-Match header", func(t *testing.T) {
		for _, withHeader := range []bool{false, true} {
			mux, docID, doc, _ := setupTextsTestMux(t)
			deleteTarget := fmt.Sprintf("/texts/%d/delete", docID)
			oversized := "If-Match=" + strings.Repeat("a", 300)

			req := httptest.NewRequest(http.MethodPost, deleteTarget, strings.NewReader(oversized))
			req.ContentLength = -1 // simulate chunked transfer
			req.TransferEncoding = []string{"chunked"}
			req.Header.Set("Content-Type", mediatypes.URLEncoded.String())
			req.Header.Set("Accept", mediatypes.ProblemJSON.String())
			if withHeader {
				req.Header.Set("If-Match", conditional.ETag(itemETagStrong(doc)))
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusRequestEntityTooLarge {
				t.Fatalf("withHeader=%v status = %d, want %d (body=%s)", withHeader, rec.Code, http.StatusRequestEntityTooLarge, rec.Body.String())
			}
		}
	})

	t.Run("POST delete with malformed form body returns 400", func(t *testing.T) {
		mux, docID, doc, _ := setupTextsTestMux(t)
		deleteTarget := fmt.Sprintf("/texts/%d/delete", docID)

		req := httptest.NewRequest(http.MethodPost, deleteTarget, strings.NewReader("If-Match=%ZZ"))
		req.Header.Set("Content-Type", mediatypes.URLEncoded.String())
		req.Header.Set("Accept", mediatypes.ProblemJSON.String())
		req.Header.Set("If-Match", conditional.ETag(itemETagStrong(doc)))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})
}

func TestIfMatchHeaderPrecedenceInHandlers(t *testing.T) {
	t.Run("stale header + valid form returns 412", func(t *testing.T) {
		mux, docID, doc, _ := setupTextsTestMux(t)
		target := fmt.Sprintf("/texts/%d", docID)
		validETag := conditional.ETag(itemETagStrong(doc))

		req := newMultipartRequest(t, map[string]string{
			nameField:                  "Hamlet Updated",
			sourceField:                string(keep),
			formFieldIfMatch: validETag,
		}, "", "")
		req.URL.Path = target
		req.Header.Set("If-Match", `"stale-etag"`)
		req.Header.Set("Accept", mediatypes.ProblemJSON.String())
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusPreconditionFailed {
			t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusPreconditionFailed, rec.Body.String())
		}
	})

	t.Run("valid header + stale form succeeds", func(t *testing.T) {
		mux, docID, doc, _ := setupTextsTestMux(t)
		target := fmt.Sprintf("/texts/%d", docID)
		validETag := conditional.ETag(itemETagStrong(doc))

		req := newMultipartRequest(t, map[string]string{
			nameField:                  "Hamlet Updated",
			sourceField:                string(keep),
			formFieldIfMatch: `"stale-etag"`,
		}, "", "")
		req.URL.Path = target
		req.Header.Set("If-Match", validETag)
		req.Header.Set("Accept", mediatypes.JSON.String())
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
		}
	})

	t.Run("absent header + valid form succeeds", func(t *testing.T) {
		mux, docID, doc, _ := setupTextsTestMux(t)
		target := fmt.Sprintf("/texts/%d", docID)
		validETag := conditional.ETag(itemETagStrong(doc))

		req := newMultipartRequest(t, map[string]string{
			nameField:                  "Hamlet Form Only",
			sourceField:                string(keep),
			formFieldIfMatch: validETag,
		}, "", "")
		req.URL.Path = target
		req.Header.Set("Accept", mediatypes.JSON.String())
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
		}
	})
}

func TestUpdateNotFoundAndErrorLinkRelations(t *testing.T) {
	t.Run("POST /texts/9999 returns 404 with TextsUpdateNotFound and rel=collection to /texts", func(t *testing.T) {
		mux, _, _, _ := setupTextsTestMux(t)
		wantDetail := i18n.Translate(language.English, i18n.TextsUpdateNotFound)

		for _, accept := range []string{mediatypes.ProblemJSON.String(), mediatypes.HTML.String()} {
			req := newMultipartRequest(t, map[string]string{nameField: "Ghost", sourceField: string(keep)}, "", "")
			req.URL.Path = "/texts/9999"
			req.Header.Set("Accept", accept)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("Accept=%s status = %d, want %d (body=%s)", accept, rec.Code, http.StatusNotFound, rec.Body.String())
			}
			assertErrorHeaders(t, rec.Header())
			if link := rec.Header().Get("Link"); !strings.Contains(link, `</texts>; rel="collection"`) {
				t.Errorf("404 Accept=%s Link = %q, want </texts>; rel=\"collection\"", accept, link)
			}
			if accept == mediatypes.ProblemJSON.String() {
				p := assertProblemJSONDescribedBy(t, rec, transport.ProblemGenericPath.String())
				if p.Detail != wantDetail {
					t.Errorf("404 Problem detail = %q, want %q", p.Detail, wantDetail)
				}
			} else if !strings.Contains(rec.Body.String(), wantDetail) {
				t.Errorf("404 HTML missing %q: %s", wantDetail, rec.Body.String())
			}
		}
	})

	t.Run("POST /texts 422 and 500 include rel=collection to /texts", func(t *testing.T) {
		mux, _, _, rw := setupTextsTestMux(t)

		req422 := newMultipartRequest(t, map[string]string{nameField: ""}, "", "")
		req422.URL.Path = CollectionPath.String()
		req422.Header.Set("Accept", mediatypes.ProblemJSON.String())
		rec422 := httptest.NewRecorder()
		mux.ServeHTTP(rec422, req422)
		if rec422.Code != http.StatusUnprocessableEntity {
			t.Fatalf("422 status = %d, want %d", rec422.Code, http.StatusUnprocessableEntity)
		}
		if link := rec422.Header().Get("Link"); !strings.Contains(link, `</texts>; rel="collection"`) {
			t.Errorf("POST /texts 422 Link = %q, want </texts>; rel=\"collection\"", link)
		}

		if err := rw.Close(); err != nil {
			t.Fatalf("close rw: %v", err)
		}
		req500 := newMultipartRequest(t, map[string]string{
			nameField:   "Valid Name",
			sourceField: string(text),
			textField:   "hello world",
		}, "", "")
		req500.URL.Path = CollectionPath.String()
		req500.Header.Set("Accept", mediatypes.ProblemJSON.String())
		rec500 := httptest.NewRecorder()
		mux.ServeHTTP(rec500, req500)
		if rec500.Code != http.StatusInternalServerError {
			t.Fatalf("500 status = %d, want %d (body=%s)", rec500.Code, http.StatusInternalServerError, rec500.Body.String())
		}
		if link := rec500.Header().Get("Link"); !strings.Contains(link, `</texts>; rel="collection"`) {
			t.Errorf("POST /texts 500 Link = %q, want </texts>; rel=\"collection\"", link)
		}
	})

	t.Run("respondRenderError writes 500 detail and rel=about across ProblemJSON and HTML", func(t *testing.T) {
		_, _, _, _ = setupTextsTestMux(t)
		detail := i18n.Translate(language.English, i18n.TextsCreateRenderError)
		escape := weblinking.New(weblinking.About, url.URL{Path: "/texts/42"}).WithTitle("Hamlet")

		for _, accept := range []string{mediatypes.ProblemJSON.String(), mediatypes.HTML.String()} {
			req := httptest.NewRequest(http.MethodPost, "/texts", nil)
			req = req.WithContext(i18n.WithLangTag(req.Context(), language.English))
			req.Header.Set("Accept", accept)
			rec := httptest.NewRecorder()

			respondRenderError(rec, req, errors.New("template failure"), detail, escape)

			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("Accept=%s status = %d, want %d", accept, rec.Code, http.StatusInternalServerError)
			}
			assertErrorHeaders(t, rec.Header())
			if link := rec.Header().Get("Link"); !strings.Contains(link, `</texts/42>; rel="about"`) {
				t.Errorf("Accept=%s Link = %q, want </texts/42>; rel=\"about\"", accept, link)
			}
			if accept == mediatypes.ProblemJSON.String() {
				p := assertProblemJSONDescribedBy(t, rec, transport.ProblemGenericPath.String())
				if p.Detail != detail {
					t.Errorf("detail = %q, want %q", p.Detail, detail)
				}
			} else if !strings.Contains(rec.Body.String(), detail) {
				t.Errorf("HTML missing %q: %s", detail, rec.Body.String())
			}
		}
	})
}

func TestPreferReturnMinimal(t *testing.T) {
	t.Run("POST /texts Prefer return=minimal omits ETag and sets flashCreated only for HTML Accept", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			accept    string
			wantFlash bool
		}{
			{"HTML accept sets created flash", mediatypes.HTML.String(), true},
			{"JSON accept skips flash", mediatypes.JSON.String(), false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				mux, _, _, _ := setupTextsTestMux(t)
				req := newMultipartRequest(t, map[string]string{
					nameField: "Macbeth",
					textField: "Fair is foul, and foul is fair.",
				}, "", "")
				req.URL.Path = CollectionPath.String()
				req.Header.Set("Prefer", string(meta.ReturnMinimal))
				req.Header.Set("Accept", tc.accept)
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)

				if rec.Code != http.StatusCreated {
					t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusCreated, rec.Body.String())
				}
				if got := rec.Header().Get("ETag"); got != "" {
					t.Errorf("ETag = %q, want empty on return=minimal", got)
				}
				if got := rec.Header().Get("Preference-Applied"); got != string(meta.ReturnMinimal) {
					t.Errorf("Preference-Applied = %q, want %q", got, meta.ReturnMinimal)
				}
				var hasCreatedFlash bool
				for _, c := range rec.Result().Cookies() {
					if c.Name == string(flashCreated) {
						hasCreatedFlash = true
					}
				}
				if hasCreatedFlash != tc.wantFlash {
					t.Errorf("hasCreatedFlash = %v, want %v", hasCreatedFlash, tc.wantFlash)
				}
			})
		}
	})

	t.Run("POST /texts/{id} Prefer return=minimal omits ETag and sets flashUpdated only for HTML Accept", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			accept    string
			wantFlash bool
		}{
			{"HTML accept sets updated flash", mediatypes.HTML.String(), true},
			{"JSON accept skips flash", mediatypes.JSON.String(), false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				mux, docID, doc, _ := setupTextsTestMux(t)
				target := fmt.Sprintf("/texts/%d", docID)
				req := newMultipartRequest(t, map[string]string{
					nameField: "Hamlet Renamed",
				}, "", "")
				req.URL.Path = target
				req.Header.Set("If-Match", conditional.ETag(itemETagStrong(doc)))
				req.Header.Set("Prefer", string(meta.ReturnMinimal))
				req.Header.Set("Accept", tc.accept)
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)

				if rec.Code != http.StatusNoContent {
					t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusNoContent, rec.Body.String())
				}
				if got := rec.Header().Get("ETag"); got != "" {
					t.Errorf("ETag = %q, want empty on return=minimal", got)
				}
				if got := rec.Header().Get("Preference-Applied"); got != string(meta.ReturnMinimal) {
					t.Errorf("Preference-Applied = %q, want %q", got, meta.ReturnMinimal)
				}
				var hasUpdatedFlash bool
				for _, c := range rec.Result().Cookies() {
					if c.Name == string(flashUpdated) {
						hasUpdatedFlash = true
					}
				}
				if hasUpdatedFlash != tc.wantFlash {
					t.Errorf("hasUpdatedFlash = %v, want %v", hasUpdatedFlash, tc.wantFlash)
				}
			})
		}
	})
}
