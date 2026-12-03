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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestOpenAPISpecsAndRefs(t *testing.T) {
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

	for _, langTag := range i18n.SupportedLanguages {
		t.Run(langTag.String(), func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, routes.DocsSpecsPath.String(), nil)
			req.Header.Set("Accept", mediatypes.OpenAPIJSON.String())
			req.Header.Set("Accept-Language", langTag.String())
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want %d: %s", routes.DocsSpecsPath, rec.Code, http.StatusOK, rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), "%!") {
				t.Errorf("GET %s body contains fmt error marker %%!", routes.DocsSpecsPath)
			}

			var spec map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
				t.Fatalf("unmarshal OpenAPI spec: %v", err)
			}
			if got := spec["openapi"]; got != "3.1.0" {
				t.Errorf("openapi = %v, want 3.1.0", got)
			}

			pathsMap, ok := spec["paths"].(map[string]any)
			if !ok {
				t.Fatalf("spec.paths has type %T, want object", spec["paths"])
			}

			for _, pat := range mergedMeta.SortedPatterns() {
				if _, ok := pathsMap[pat.String()]; !ok {
					t.Errorf("spec.paths missing pattern %s", pat)
				}
			}

			// Parameterized route must declare its path parameter.
			itemRaw, ok := pathsMap[texts.ItemPathPattern.String()].(map[string]any)
			if !ok {
				t.Fatalf("missing path item for %s", texts.ItemPathPattern)
			}
			params, ok := itemRaw["parameters"].([]any)
			if !ok || len(params) == 0 {
				t.Fatalf("%s missing parameters in OpenAPI spec", texts.ItemPathPattern)
			}
			firstParam, _ := params[0].(map[string]any)
			if firstParam["name"] != "textID" || firstParam["in"] != "path" || firstParam["required"] != true {
				t.Errorf("%s first parameter = %#v, want required path param textID", texts.ItemPathPattern, firstParam)
			}

			// Every $ref emitted in the OpenAPI spec must resolve to 200 on the mux.
			var refs []string
			collectRefs(spec, &refs)
			if len(refs) == 0 {
				t.Fatal("expected non-empty $refs in OpenAPI spec")
			}

			expectedRefs := []string{
				"/docs/schemas/texts/create",
				"/docs/schemas/texts/update",
				"/docs/schemas/texts/item",
				"/docs/schemas/texts/item/merge-patch",
				"/docs/schemas/texts/item/file",
				"/docs/schemas/texts/item/status",
				"/docs/problems/generic",
				"/docs/problems/errors",
			}
			for _, want := range expectedRefs {
				if !slices.Contains(refs, want) {
					t.Errorf("expected $ref %q not found in OpenAPI spec (got %v)", want, refs)
				}
			}

			seen := make(map[string]struct{}, len(refs))
			for _, ref := range refs {
				if _, ok := seen[ref]; ok {
					continue
				}
				seen[ref] = struct{}{}

				refReq := httptest.NewRequest(http.MethodGet, ref, nil)
				refReq.Header.Set("Accept", mediatypes.SchemaJSON.String())
				refReq.Header.Set("Accept-Language", langTag.String())
				refRec := httptest.NewRecorder()
				handler.ServeHTTP(refRec, refReq)
				if refRec.Code != http.StatusOK {
					t.Errorf("GET $ref %q status = %d, want %d", ref, refRec.Code, http.StatusOK)
				}
				if strings.Contains(refRec.Body.String(), "%!") {
					t.Errorf("GET $ref %q body contains fmt error marker %%!", ref)
				}
			}
		})
	}
}

func collectRefs(v any, out *[]string) {
	switch node := v.(type) {
	case map[string]any:
		if ref, ok := node["$ref"].(string); ok && ref != "" {
			*out = append(*out, ref)
		}
		for _, child := range node {
			collectRefs(child, out)
		}
	case []any:
		for _, child := range node {
			collectRefs(child, out)
		}
	}
}
