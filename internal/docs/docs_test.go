package docs_test

import (
	"customcomplete/internal/docs"
	"customcomplete/internal/home"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/suggestions"
	"customcomplete/internal/texts"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
	metaDocs, err := docs.Meta()
	if err != nil {
		t.Fatalf("docs.Meta: %v", err)
	}
	mergedMeta, err := meta.MergeMeta(metaHome, metaTexts, metaSuggestions, metaDocs)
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
			for _, indexPath := range []string{routes.DocsPath.String(), routes.DocsSchemasPath.String()} {
				for _, accept := range []mediatypes.Type{mediatypes.HTML, mediatypes.LinksetJSON} {
					req := httptest.NewRequest(http.MethodGet, indexPath, nil)
					req.Header.Set("Accept", accept.String())
					req.Header.Set("Accept-Language", langTag.String())
					rec := httptest.NewRecorder()
					handler.ServeHTTP(rec, req)
					if rec.Code != http.StatusOK {
						t.Errorf("GET %s (%s) status = %d, want %d", indexPath, accept, rec.Code, http.StatusOK)
					}
					if strings.Contains(rec.Body.String(), "%!") {
						t.Errorf("GET %s (%s) body contains fmt error marker %%!", indexPath, accept)
					}
				}
			}

			for _, pat := range mergedMeta.SortedPatterns() {
				mp := mergedMeta[pat]
				if mp == nil || mp.DocPath.IsZero() {
					continue
				}
				for _, accept := range []mediatypes.Type{mediatypes.HTML, mediatypes.Markdown} {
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
					if accept == mediatypes.HTML && strings.Contains(body, `href=""`) {
						t.Errorf("GET %s (%s) body contains empty href=\"\"", mp.DocPath, accept)
					}
					if accept == mediatypes.Markdown && strings.Contains(body, `]()`) {
						t.Errorf("GET %s (%s) body contains empty Markdown link ]()", mp.DocPath, accept)
					}
					if mp.DocPath == routes.DocsPath.Join("home") {
						T := i18n.Func(langTag)
						for _, wantTitle := range []string{
							T(i18n.NavigationDocumentation),
							T(i18n.NavigationDocsSpecs),
						} {
							if !strings.Contains(body, wantTitle) {
								t.Errorf("GET %s (%s) body missing localized title %q", mp.DocPath, accept, wantTitle)
							}
						}
					}
					for _, dead := range deadPrefixes {
						if strings.Contains(body, dead) {
							t.Errorf("GET %s (%s) body contains dead link prefix %q", mp.DocPath, accept, dead)
						}
					}
					if mp.DocPath == routes.DocsPath.Join("texts") && !strings.Contains(body, "no-cache") {
						t.Errorf("GET %s (%s) body missing no-cache", mp.DocPath, accept)
					}
				}
			}

			for _, relPath := range []string{docs.LinkRelsPath.String(), docs.LinkRelDeleteForm.String()} {
				req := httptest.NewRequest(http.MethodGet, relPath, nil)
				req.Header.Set("Accept", mediatypes.HTML.String())
				req.Header.Set("Accept-Language", langTag.String())
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Errorf("GET %s status = %d, want %d", relPath, rec.Code, http.StatusOK)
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

			for _, optPath := range []string{routes.DocsPath.String(), docs.LinkRelsPath.String(), routes.DocsPath.Join("texts").String()} {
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
		})
	}
}
