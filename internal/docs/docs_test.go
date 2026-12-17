package docs_test

import (
	"customcomplete/internal/docs"
	"customcomplete/internal/errs"
	"customcomplete/internal/home"
	"customcomplete/internal/i18n"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/suggestions"
	"customcomplete/internal/texts"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gitB3tter/httpkit/mediatype"
)

func TestResourceDocsHTMLAndMarkdown(t *testing.T) {
	metaHome, err := home.Meta()
	if err != nil {
		t.Fatalf("home.Meta: %v", err)
	}
	metaTexts, err := texts.Meta()
	if err != nil {
		t.Fatalf("texts.Meta: %v", err)
	}
	metaSuggestions, err := suggestions.Meta()
	if err != nil {
		t.Fatalf("suggestions.Meta: %v", err)
	}
	mergedMeta, err := meta.MergeMeta(meta.Config{RootPath: routes.RootPath, SpecsPath: routes.DocsSpecsPath}, metaHome, metaTexts, metaSuggestions)
	if err != nil {
		t.Fatalf("meta.MergeMeta: %v", err)
	}

	baseTemplates, err := ui.NewBaseTemplates()
	if err != nil {
		t.Fatalf("ui.NewBaseTemplates: %v", err)
	}

	docsHandler, err := docs.NewHandler(baseTemplates, mergedMeta)
	if err != nil {
		t.Fatalf("docs.NewHandler: %v", err)
	}

	mux := transport.NewMux()
	docsHandler.Register(mux)
	handler := transport.NegotiateLanguage(mux)

	deadPrefixes := []string{
		"/docs/linkrels#",
		"/docs/mediatypes#",
		"/docs/constraints#",
	}

	for _, langTag := range i18n.SupportedLanguages {
		t.Run(langTag.String(), func(t *testing.T) {
			for _, indexPath := range []string{routes.DocsPath.String()} {
				for _, accept := range []mediatype.Type{mediatype.HTML, mediatype.LinksetJSON} {
					req := httptest.NewRequest(http.MethodGet, indexPath, nil)
					req.Header.Set("Accept", accept.String())
					req.Header.Set("Accept-Language", langTag.String())
					rec := httptest.NewRecorder()
					handler.ServeHTTP(rec, req)
					if rec.Code != http.StatusOK {
						t.Errorf("GET %s (%s) status = %d, want %d", indexPath, accept, rec.Code, http.StatusOK)
					}
					body := rec.Body.String()
					if strings.Contains(body, "%!") {
						t.Errorf("GET %s (%s) body contains fmt error marker %%!", indexPath, accept)
					}
					if accept == mediatype.HTML {
						if count := strings.Count(body, "<main"); count != 1 {
							t.Errorf("GET %s HTML has %d <main> elements, want 1", indexPath, count)
						}
						if count := strings.Count(body, "<h1"); count != 1 {
							t.Errorf("GET %s HTML has %d <h1> elements, want 1", indexPath, count)
						}
					}
				}
			}

			for _, pat := range mergedMeta.SortedPatterns() {
				mp := mergedMeta.MustResource(pat)
				for _, accept := range []mediatype.Type{mediatype.HTML, mediatype.Markdown} {
					req := httptest.NewRequest(http.MethodGet, mp.DocPath.String(), nil)
					req.Header.Set("Accept", accept.String())
					req.Header.Set("Accept-Language", langTag.String())
					rec := httptest.NewRecorder()
					handler.ServeHTTP(rec, req)
					if rec.Code != http.StatusOK {
						t.Fatalf("GET %s (%s) status = %d, want %d: %s", mp.DocPath, accept, rec.Code, http.StatusOK, rec.Body.String())
					}
					body := rec.Body.String()
					if strings.Contains(body, "%!") {
						t.Errorf("GET %s (%s) body contains fmt error marker %%!", mp.DocPath, accept)
					}
					if !strings.Contains(body, pat.String()) {
						t.Errorf("GET %s (%s) body missing pattern %q", mp.DocPath, accept, pat.String())
					}
					if accept == mediatype.HTML && strings.Contains(body, `href=""`) {
						t.Errorf("GET %s (%s) body contains empty href=\"\"", mp.DocPath, accept)
					}
					if accept == mediatype.HTML {
						if count := strings.Count(body, "<main"); count != 1 {
							t.Errorf("GET %s HTML has %d <main> elements, want 1", mp.DocPath, count)
						}
						if count := strings.Count(body, "<h1"); count != 1 {
							t.Errorf("GET %s HTML has %d <h1> elements, want 1", mp.DocPath, count)
						}
					}
					if accept == mediatype.Markdown && strings.Contains(body, `]()`) {
						t.Errorf("GET %s (%s) body contains empty Markdown link ]()", mp.DocPath, accept)
					}
					for _, dead := range deadPrefixes {
						if strings.Contains(body, dead) {
							t.Errorf("GET %s (%s) body contains dead link prefix %q", mp.DocPath, accept, dead)
						}
					}
					if mp.DocPath == routes.DocsPath.MustJoin("texts") && !strings.Contains(body, "no-cache") {
						t.Errorf("GET %s (%s) body missing no-cache", mp.DocPath, accept)
					}
					if mp.DocPath == routes.DocsPath.MustJoin("suggestions") {
						wantDefault := i18n.Translate(langTag, i18n.DocsConstraintsDefault, "5")
						wantFormat := i18n.Translate(langTag, i18n.DocsConstraintsFormat, "uri-reference")
						for _, want := range []string{wantDefault, wantFormat} {
							if !strings.Contains(body, want) {
								t.Errorf("GET %s (%s) body missing %q", mp.DocPath, accept, want)
							}
						}
					}
					if mp.DocPath == routes.DocsPath.MustJoin("home") {
						for _, want := range []string{
							"service-doc",
							routes.DocsPath.String(),
							i18n.Translate(langTag, i18n.DocsServiceDocDescription),
							"service-desc",
							routes.DocsSpecsPath.String(),
							i18n.Translate(langTag, i18n.DocsServiceDescDescription),
						} {
							if !strings.Contains(body, want) {
								t.Errorf("GET %s (%s) body missing %q", mp.DocPath, accept, want)
							}
						}
					}
				}
			}

			for _, relPath := range []string{docs.LinkRelsPath.String(), docs.LinkRelDeleteForm.String()} {
				req := httptest.NewRequest(http.MethodGet, relPath, nil)
				req.Header.Set("Accept", mediatype.HTML.String())
				req.Header.Set("Accept-Language", langTag.String())
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Errorf("GET %s status = %d, want %d", relPath, rec.Code, http.StatusOK)
				}
				body := rec.Body.String()
				if count := strings.Count(body, "<main"); count != 1 {
					t.Errorf("GET %s HTML has %d <main> elements, want 1", relPath, count)
				}
				if count := strings.Count(body, "<h1"); count != 1 {
					t.Errorf("GET %s HTML has %d <h1> elements, want 1", relPath, count)
				}
				linkHeader := rec.Header().Get("Link")
				if linkHeader == "" {
					t.Errorf("GET %s Link header is empty", relPath)
				}
				for _, wantRel := range []string{`rel="self"`, `rel="up"`} {
					if !strings.Contains(linkHeader, wantRel) {
						t.Errorf("GET %s Link header = %q, missing %s", relPath, linkHeader, wantRel)
					}
				}
			}

			for _, optPath := range []string{routes.DocsPath.String(), docs.LinkRelsPath.String(), routes.DocsPath.MustJoin("texts").String()} {
				req := httptest.NewRequest(http.MethodOptions, optPath, nil)
				req.Header.Set("Accept-Language", langTag.String())
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				if rec.Code != http.StatusNoContent {
					t.Errorf("OPTIONS %s status = %d, want %d", optPath, rec.Code, http.StatusNoContent)
				}
				if got := rec.Header().Get("Allow"); got != "GET, HEAD, OPTIONS" {
					t.Errorf("OPTIONS %s Allow = %q, want %q", optPath, got, "GET, HEAD, OPTIONS")
				}
				if got := rec.Header().Get("Content-Language"); got != "" {
					t.Errorf("OPTIONS %s Content-Language = %q, want empty", optPath, got)
				}
			}

			for _, ps := range []struct {
				path   string
				wantUp string
			}{
				{transport.ProblemGenericPath.String(), routes.DocsPath.String()},
				{transport.ProblemErrorsPath.String(), routes.DocsPath.String()},
				{errs.SchemaPath.String(), routes.DocsPath.String()},
			} {
				req := httptest.NewRequest(http.MethodGet, ps.path, nil)
				req.Header.Set("Accept", mediatype.SchemaJSON.String())
				req.Header.Set("Accept-Language", langTag.String())
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Fatalf("GET %s status = %d, want %d", ps.path, rec.Code, http.StatusOK)
				}
				var parsed map[string]any
				if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
					t.Fatalf("GET %s invalid JSON: %v", ps.path, err)
				}
				title, _ := parsed["title"].(string)
				if title == "" {
					t.Errorf("GET %s schema missing title", ps.path)
				}
				linkHeader := rec.Header().Get("Link")
				wantSelf := `<` + ps.path + `>; rel="self"`
				if !strings.Contains(linkHeader, wantSelf) || !strings.Contains(linkHeader, `title="`+title+`"`) {
					t.Errorf("GET %s Link = %q, want titled self %q", ps.path, linkHeader, title)
				}
				wantUp := `<` + ps.wantUp + `>; rel="up"`
				if !strings.Contains(linkHeader, wantUp) {
					t.Errorf("GET %s Link = %q, want %s", ps.path, linkHeader, wantUp)
				}
			}
		})
	}
}
