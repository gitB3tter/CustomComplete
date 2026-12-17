package main

import (
	"context"
	"customcomplete/internal/catalog"
	"customcomplete/internal/constraints"
	"customcomplete/internal/docs"
	"customcomplete/internal/home"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/progress"
	"customcomplete/internal/routes"
	"customcomplete/internal/store"
	"customcomplete/internal/suggestions"
	"customcomplete/internal/textprocessing"
	"customcomplete/internal/texts"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCreateToSuggestionsFlow(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test.db")

	readWrite, err := store.GetReadWrite(dbPath)
	if err != nil {
		t.Fatalf("create readWrite for test: %v", err)
	}
	t.Cleanup(func() { readWrite.Close() })

	read, err := store.GetRead(dbPath)
	if err != nil {
		t.Fatalf("create read for test: %v", err)
	}
	t.Cleanup(func() { read.Close() })

	broker := progress.NewBroker()
	jobs := make(chan int64, 100)
	var wg sync.WaitGroup
	ctxWorker, cancelWorkers := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancelWorkers()
		wg.Wait()
	})
	wg.Add(1)
	go textprocessing.Worker(ctxWorker, 1, readWrite, read, broker, jobs, &wg)

	service := catalog.NewService(readWrite, read, broker, jobs)

	testLabelRaw := "testlabel"
	testLabel, codedErr := constraints.ParseLabel(testLabelRaw)
	if codedErr != nil {
		t.Fatalf(`parse "%s" as label: %v`, testLabelRaw, err)
	}
	testContentsRaw := []byte("CustomComplete turns text into your own autocomplete engine. Upload, paste, or type text; it learns from it and suggests the next word or completes the one you're typing. Go + SQLite, with a server-rendered Web-UI and a REST API.")
	testContents, codedErr := catalog.ParseSourceContents(testContentsRaw)
	if codedErr != nil {
		t.Fatalf(`parse "%s" as contents: %v`, testContentsRaw, err)
	}

	_, docID, err := service.CreateDocument(testLabel, constraints.DeriveSafeFilename(testLabelRaw), testContents)
	if err != nil {
		t.Fatalf(`error creating Document: %v`, err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		status, err := service.GetDocumentStatus(docID)
		if err != nil {
			t.Fatalf("get progress: %v", err)
		}
		if status == catalog.StatusComplete {
			break
		}
		if status == catalog.StatusFailed {
			t.Fatalf("document processing failed")
		}
		if time.Now().After(deadline) {
			t.Fatalf("test-text processing took too long (last status: %s)", status)
		}
		time.Sleep(10 * time.Millisecond)
	}

	baseTemplates, err := ui.NewBaseTemplates()
	if err != nil {
		t.Errorf("get basetemplates: %v", err)
	}

	metaHome, err := home.Meta()
	if err != nil {
		t.Fatalf("home meta: %v", err)
	}
	metaTexts, err := texts.Meta()
	if err != nil {
		t.Fatalf("texts meta: %v", err)
	}
	metaSuggestions, err := suggestions.Meta()
	if err != nil {
		t.Fatalf("suggestions meta: %v", err)
	}
	mergedMeta, err := meta.MergeMeta(meta.Config{RootPath: routes.RootPath, SpecsPath: routes.DocsSpecsPath}, metaHome, metaTexts, metaSuggestions)
	if err != nil {
		t.Fatalf("merge meta: %v", err)
	}

	handler, err := suggestions.NewHandler(read, baseTemplates, mergedMeta)
	if err != nil {
		t.Fatalf("suggestions handler: %v", err)
	}
	mux := transport.NewMux()
	handler.Register(mux)

	tests := map[string][]string{
		"CustomComplete ":                 {"turns"},
		"CustomComplete turns text into ": {"your"},
		"CustomComplete turns text into your own autocomplete engine ":                {"Upload"},
		"CustomComplete turns text into your own autocomplete engine. Upload ":        {"paste"},
		"CustomComplete turns text into your own autocomplete engine. Upload, p":      {"paste"},
		"CustomComplete turns text into your own autocomplete engine. Upload, paste,": {"or"},
		"a":       {"and", "autocomplete"},
		"t":       {"turns", "type", "the", "typing"},
		"YOU'RE ": {"typing"},
		"zzzzz":   {},
	}

	for context, expect := range tests {
		t.Run(context, func(t *testing.T) {
			rec := httptest.NewRecorder()
			query := url.Values{}
			query.Add("text", context)
			target := routes.SuggestionsPath.URL()
			target.RawQuery = query.Encode()
			r := httptest.NewRequest("GET", target.String(), nil)
			r.Header.Add("Accept", mediatypes.LinksetJSON.String())
			mux.ServeHTTP(rec, r)
			var body struct {
				Linkset []struct {
					Item []struct {
						Href  string `json:"href"`
						Title string `json:"title"`
					} `json:"item"`
				} `json:"linkset"`
			}
			if rec.Code != http.StatusOK {
				t.Fatalf(`received status %d for suggestions for "%s"`, rec.Code, context)
			} else if rec.Header().Get("Content-Type") != mediatypes.LinksetJSON.String() {
				t.Fatalf(`received content type %s for suggestions for "%s"`, rec.Header().Get("Content-Type"), context)
			} else if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal body %q: %v", rec.Body.String(), err)
			} else if len(body.Linkset) == 0 {
				t.Fatalf("expected non-empty linkset, got: %s", rec.Body.String())
			}
			var suggestions []string
			for _, item := range body.Linkset[0].Item {
				suggestions = append(suggestions, item.Title)
			}
			if len(expect) == 0 && len(suggestions) != 0 {
				t.Fatalf("expected no suggestions, got %v", suggestions)
			}
			for _, expected := range expect {
				if !slices.Contains(suggestions, expected) {
					t.Fatalf(`suggestions dont contain "%s" for context "%s"`, expected, context)
				}
			}
		})

	}

}

func TestMainMuxVerify(t *testing.T) {
	origin, err := url.Parse("http://localhost:8080")
	if err != nil {
		t.Fatalf("parse origin: %v", err)
	}
	weblinking.Init(origin)

	dbPath := filepath.Join(t.TempDir(), "test.db")
	readWrite, err := store.GetReadWrite(dbPath)
	if err != nil {
		t.Fatalf("get readwrite db: %v", err)
	}
	defer readWrite.Close()
	read, err := store.GetRead(dbPath)
	if err != nil {
		t.Fatalf("get read db: %v", err)
	}
	defer read.Close()

	baseTemplates, err := ui.NewBaseTemplates()
	if err != nil {
		t.Fatalf("base templates: %v", err)
	}

	metaHome, err := home.Meta()
	if err != nil {
		t.Fatalf("home meta: %v", err)
	}
	metaTexts, err := texts.Meta()
	if err != nil {
		t.Fatalf("texts meta: %v", err)
	}
	metaSuggestions, err := suggestions.Meta()
	if err != nil {
		t.Fatalf("suggestions meta: %v", err)
	}
	mergedMeta, err := meta.MergeMeta(meta.Config{RootPath: routes.RootPath, SpecsPath: routes.DocsSpecsPath}, metaHome, metaTexts, metaSuggestions)
	if err != nil {
		t.Fatalf("merge meta: %v", err)
	}

	mainMux := transport.NewMux()

	homeHandler, err := home.NewHandler(baseTemplates.MustFork(), mergedMeta)
	if err != nil {
		t.Fatalf("home handler: %v", err)
	}
	homeHandler.Register(mainMux)

	textService := catalog.NewService(readWrite, read, progress.NewBroker(), make(chan int64, 1))
	textsHandler, err := texts.NewHandler(textService, baseTemplates.MustFork(), mergedMeta)
	if err != nil {
		t.Fatalf("texts handler: %v", err)
	}
	textsHandler.Register(mainMux)

	suggestHandler, err := suggestions.NewHandler(read, baseTemplates.MustFork(), mergedMeta)
	if err != nil {
		t.Fatalf("suggestions handler: %v", err)
	}
	suggestHandler.Register(mainMux)

	docsHandler, err := docs.NewHandler(baseTemplates.MustFork(), mergedMeta)
	if err != nil {
		t.Fatalf("docs handler: %v", err)
	}
	docsHandler.Register(mainMux)

	if err := mainMux.Verify(mergedMeta); err != nil {
		t.Fatalf("mainMux.Verify failed: %v", err)
	}

	for _, method := range []string{http.MethodPost, http.MethodPatch, http.MethodDelete, http.MethodPut} {
		req := httptest.NewRequest(method, "/texts/new", nil)
		rec := httptest.NewRecorder()
		mainMux.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s /texts/new status = %d, want %d", method, rec.Code, http.StatusMethodNotAllowed)
		}
		if got := rec.Header().Get("Allow"); got != "GET, HEAD, OPTIONS" {
			t.Errorf("%s /texts/new Allow = %q, want %q", method, got, "GET, HEAD, OPTIONS")
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/texts/new", nil)
	rec := httptest.NewRecorder()
	mainMux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /texts/new status = %d, want %d", rec.Code, http.StatusOK)
	}

	rootHandler := transport.NegotiateLanguage(mainMux)
	rootReq := httptest.NewRequest(http.MethodGet, "/", nil)
	rootReq.Header.Set("Accept", mediatypes.HTML.String())
	rootRec := httptest.NewRecorder()
	rootHandler.ServeHTTP(rootRec, rootReq)
	if rootRec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", rootRec.Code, http.StatusOK)
	}
	rootBody := rootRec.Body.String()
	if count := strings.Count(rootBody, "<main"); count != 1 {
		t.Errorf("GET / HTML has %d <main> elements, want 1", count)
	}
	if count := strings.Count(rootBody, "<h1"); count != 1 {
		t.Errorf("GET / HTML has %d <h1> elements, want 1", count)
	}
	linkHeader := rootRec.Header().Get("Link")
	for _, want := range []string{
		`</texts>; rel="related"`,
		`</docs>; rel="service-doc"`,
		`</docs/specs>; rel="service-desc"; type="application/vnd.oai.openapi+json"`,
	} {
		if !strings.Contains(linkHeader, want) {
			t.Errorf("GET / Link header = %q, missing %q", linkHeader, want)
		}
	}
	if strings.Contains(linkHeader, `rel="collection"`) {
		t.Errorf("GET / Link header = %q, unexpectedly contains rel=\"collection\"", linkHeader)
	}
}
