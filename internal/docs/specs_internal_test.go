package docs

import (
	"customcomplete/internal/cache"
	"customcomplete/internal/meta"
	"customcomplete/internal/schema"
	"customcomplete/internal/transport"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/prefer"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

func TestPathParams(t *testing.T) {
	t.Run("emits OpenAPI path parameters in template order", func(t *testing.T) {
		pattern := routepath.MustTemplate("/texts/{textId}/items/{id}")
		params := map[routepath.Param]schema.Schema{
			routepath.MustParam("textId"): schema.New(schema.Integer).
				WithFormat("int64").
				WithMinimum(1).
				WithDescription("Document identifier"),
			routepath.MustParam("id"): schema.New(schema.String),
		}

		components := newComponents()
		got := pathParams(pattern, params, &components)
		if len(got) != 2 {
			t.Fatalf("len(got) = %d, want 2 (%#v)", len(got), got)
		}

		wantRefs := []string{"#/components/parameters/textId", "#/components/parameters/id"}
		for i, wantRef := range wantRefs {
			if got[i].Ref != wantRef {
				t.Errorf("got[%d].Ref = %q, want %q", i, got[i].Ref, wantRef)
			}
		}

		item := openAPIPathItem{Parameters: got}
		b, err := json.Marshal(item)
		if err != nil {
			t.Fatalf("json.Marshal(openAPIPathItem): %v", err)
		}
		var raw map[string]any
		if err := json.Unmarshal(b, &raw); err != nil {
			t.Fatalf("json.Unmarshal: %v", err)
		}
		rawParams, ok := raw["parameters"].([]any)
		if !ok || len(rawParams) != 2 {
			t.Fatalf("JSON parameters = %#v, want 2 items: %s", raw["parameters"], string(b))
		}

		for i, wantRef := range wantRefs {
			obj, _ := rawParams[i].(map[string]any)
			if len(obj) != 1 || obj["$ref"] != wantRef {
				t.Errorf("rawParams[%d] = %#v, want only $ref %q", i, obj, wantRef)
			}
		}

		if len(components.Parameters) != 2 {
			t.Fatalf("len(components.Parameters) = %d, want 2 (%#v)", len(components.Parameters), components.Parameters)
		}
		compBytes, err := json.Marshal(components)
		if err != nil {
			t.Fatalf("json.Marshal(components): %v", err)
		}
		var rawComp map[string]any
		if err := json.Unmarshal(compBytes, &rawComp); err != nil {
			t.Fatalf("json.Unmarshal(components): %v", err)
		}
		compParams, _ := rawComp["parameters"].(map[string]any)

		first, _ := compParams["textId"].(map[string]any)
		if first["name"] != "textId" || first["in"] != "path" || first["required"] != true {
			t.Errorf("first param = %#v", first)
		}
		firstSchema, _ := first["schema"].(map[string]any)
		if firstSchema["type"] != "integer" || firstSchema["format"] != "int64" || firstSchema["minimum"] != float64(1) || firstSchema["description"] != "Document identifier" {
			t.Errorf("first schema = %#v", firstSchema)
		}

		second, _ := compParams["id"].(map[string]any)
		if second["name"] != "id" || second["in"] != "path" || second["required"] != true {
			t.Errorf("second param = %#v", second)
		}
		secondSchema, _ := second["schema"].(map[string]any)
		if secondSchema["type"] != "string" {
			t.Errorf("second schema = %#v", secondSchema)
		}
		if _, hasDesc := secondSchema["description"]; hasDesc {
			t.Errorf("second schema unexpectedly has description: %#v", secondSchema)
		}
	})

	t.Run("returns nil and omits parameters for static path", func(t *testing.T) {
		components := newComponents()
		if got := pathParams(routepath.MustPath("/texts"), nil, &components); got != nil {
			t.Errorf("pathParams(/texts, nil, &components) = %#v, want nil", got)
		}
		if len(components.Parameters) != 0 {
			t.Errorf("len(components.Parameters) = %d, want 0", len(components.Parameters))
		}

		b, err := json.Marshal(openAPIPathItem{Parameters: nil})
		if err != nil {
			t.Fatalf("json.Marshal(openAPIPathItem): %v", err)
		}
		var raw map[string]any
		if err := json.Unmarshal(b, &raw); err != nil {
			t.Fatalf("json.Unmarshal: %v", err)
		}
		if _, ok := raw["parameters"]; ok {
			t.Errorf("JSON unexpectedly contains parameters: %s", string(b))
		}
	})
}

func TestGenericResponses(t *testing.T) {
	textFn := func(s string) func(language.Tag) string {
		return func(language.Tag) string { return s }
	}
	getHTML := meta.Get{
		Responses: meta.Responses{{Type: mediatype.HTML}},
	}

	staticRes, err := meta.NewResource(
		routepath.MustPath("/texts"),
		nil,
		textFn("Texts"),
		textFn("Texts desc"),
		getHTML,
		nil,
		meta.ResourceConfig{DocPath: routepath.MustPath("/docs/texts")},
	)
	if err != nil {
		t.Fatalf("NewResource(static): %v", err)
	}

	paramRes, err := meta.NewResource(
		routepath.MustTemplate("/texts/{textID}"),
		map[routepath.Param]schema.Schema{
			routepath.MustParam("textID"): schema.New(schema.String),
		},
		textFn("Text item"),
		textFn("Text item desc"),
		getHTML,
		nil,
		meta.ResourceConfig{DocPath: routepath.MustPath("/docs/texts/item")},
	)
	if err != nil {
		t.Fatalf("NewResource(param): %v", err)
	}

	for _, langTag := range []language.Tag{language.English, language.German} {
		t.Run("static/"+langTag.String(), func(t *testing.T) {
			got := genericResponses(staticRes, langTag)
			if len(got) != 2 {
				t.Fatalf("len(got) = %d, want 2 (%#v)", len(got), got)
			}
			if _, has404 := got["404"]; has404 {
				t.Errorf("static resource unexpectedly includes 404")
			}
			if want := transport.ProblemGenericSchema(langTag).Description; got["4XX"].Description == "" || got["4XX"].Description != want {
				t.Errorf("4XX description = %q, want %q", got["4XX"].Description, want)
			}
			if want := transport.StatusText(langTag, http.StatusInternalServerError); got["500"].Description == "" || got["500"].Description != want {
				t.Errorf("500 description = %q, want %q", got["500"].Description, want)
			}
		})

		t.Run("parameterized/"+langTag.String(), func(t *testing.T) {
			got := genericResponses(paramRes, langTag)
			if len(got) != 3 {
				t.Fatalf("len(got) = %d, want 3 (%#v)", len(got), got)
			}
			if want := transport.ProblemGenericSchema(langTag).Description; got["4XX"].Description == "" || got["4XX"].Description != want {
				t.Errorf("4XX description = %q, want %q", got["4XX"].Description, want)
			}
			if want := transport.StatusText(langTag, http.StatusInternalServerError); got["500"].Description == "" || got["500"].Description != want {
				t.Errorf("500 description = %q, want %q", got["500"].Description, want)
			}
			if want := transport.StatusText(langTag, http.StatusNotFound); got["404"].Description == "" || got["404"].Description != want {
				t.Errorf("404 description = %q, want %q", got["404"].Description, want)
			}
		})
	}
}

func TestBuildSpecTagsSummaryAndOperationID(t *testing.T) {
	bilingual := func(en, de string) func(language.Tag) string {
		return func(tag language.Tag) string {
			if tag == language.German {
				return de
			}
			return en
		}
	}
	getHTML := meta.Get{
		Responses: meta.Responses{{Type: mediatype.HTML}},
	}

	rootPat := routepath.MustPath("/")
	textsPat := routepath.MustPath("/texts")
	itemPat := routepath.MustTemplate("/texts/{textID}")
	filePat := routepath.MustTemplate("/texts/{textID}/file")
	customPat := routepath.MustTemplate("/custom/{textID}")
	suggestionsPat := routepath.MustPath("/suggestions")

	mustRes := func(pat routepath.Pattern, pathParams map[routepath.Param]schema.Schema, enTitle, deTitle, enDesc, deDesc string, links meta.Links, docPath routepath.Path) *meta.Resource {
		t.Helper()
		res, err := meta.NewResource(
			pat,
			pathParams,
			bilingual(enTitle, deTitle),
			bilingual(enDesc, deDesc),
			getHTML,
			links,
			meta.ResourceConfig{DocPath: docPath},
		)
		if err != nil {
			t.Fatalf("NewResource(%s): %v", pat, err)
		}
		return res
	}

	idParams := map[routepath.Param]schema.Schema{routepath.MustParam("textID"): schema.New(schema.String)}
	m := meta.NewMeta(meta.Config{}, meta.Resources{
		rootPat: mustRes(rootPat, nil, "Home", "Startseite", "Home desc", "Startseite desc", meta.Links{
			meta.NewMetaLink(weblinking.Related, textsPat, nil),
		}, routepath.MustPath("/docs/home")),
		textsPat: mustRes(textsPat, nil, "Texts", "Texte", "Texts desc", "Texte desc", meta.Links{
			meta.NewMetaLink(weblinking.Up, rootPat, nil),
		}, routepath.MustPath("/docs/texts")),
		itemPat: mustRes(itemPat, idParams, "Text", "Text", "Text desc", "Text desc", meta.Links{
			meta.NewMetaLink(weblinking.Collection, textsPat, nil),
		}, routepath.MustPath("/docs/texts/item")),
		filePat: mustRes(filePat, idParams, "File", "Datei", "File desc", "Datei desc", meta.Links{
			meta.NewMetaLink(weblinking.Up, itemPat, nil),
		}, routepath.MustPath("/docs/texts/file")),
		customPat: mustRes(customPat, idParams, "Custom", "Benutzerdefiniert", "Custom desc", "Benutzerdefiniert desc", meta.Links{
			meta.NewMetaLink(weblinking.About, itemPat, nil),
		}, routepath.MustPath("/docs/custom/item")),
		suggestionsPat: mustRes(suggestionsPat, nil, "Suggestions", "Vorschläge", "Suggestions desc", "Vorschläge desc", meta.Links{
			meta.NewMetaLink(weblinking.Up, rootPat, nil),
		}, routepath.MustPath("/docs/suggestions")),
	})

	t.Run("localized tags, summaries, and invariant operationIds", func(t *testing.T) {
		type langCase struct {
			lang        language.Tag
			wantTags    []openAPITag
			wantOpTag   map[routepath.Pattern]string
			wantSummary map[routepath.Pattern]string
		}
		cases := []langCase{
			{
				lang: language.English,
				wantTags: []openAPITag{
					{Name: "Home", Description: "Home desc", ExternalDocs: &openAPIExternalDocs{URL: "/docs/home"}},
					{Name: "Texts", Description: "Texts desc", ExternalDocs: &openAPIExternalDocs{URL: "/docs/texts"}},
					{Name: "Suggestions", Description: "Suggestions desc", ExternalDocs: &openAPIExternalDocs{URL: "/docs/suggestions"}},
				},
				wantOpTag: map[routepath.Pattern]string{
					rootPat:        "Home",
					suggestionsPat: "Suggestions",
					textsPat:       "Texts",
					itemPat:        "Texts",
					filePat:        "Texts",
					customPat:      "Texts",
				},
				wantSummary: map[routepath.Pattern]string{
					rootPat:        "Home",
					suggestionsPat: "Suggestions",
					textsPat:       "Texts",
					itemPat:        "Text",
					filePat:        "File",
					customPat:      "Custom",
				},
			},
			{
				lang: language.German,
				wantTags: []openAPITag{
					{Name: "Startseite", Description: "Startseite desc", ExternalDocs: &openAPIExternalDocs{URL: "/docs/home"}},
					{Name: "Texte", Description: "Texte desc", ExternalDocs: &openAPIExternalDocs{URL: "/docs/texts"}},
					{Name: "Vorschläge", Description: "Vorschläge desc", ExternalDocs: &openAPIExternalDocs{URL: "/docs/suggestions"}},
				},
				wantOpTag: map[routepath.Pattern]string{
					rootPat:        "Startseite",
					suggestionsPat: "Vorschläge",
					textsPat:       "Texte",
					itemPat:        "Texte",
					filePat:        "Texte",
					customPat:      "Texte",
				},
				wantSummary: map[routepath.Pattern]string{
					rootPat:        "Startseite",
					suggestionsPat: "Vorschläge",
					textsPat:       "Texte",
					itemPat:        "Text",
					filePat:        "Datei",
					customPat:      "Benutzerdefiniert",
				},
			},
		}

		wantOpIDs := map[routepath.Pattern]string{
			rootPat:        "getHome",
			suggestionsPat: "getSuggestions",
			textsPat:       "getTexts",
			itemPat:        "getTextsItem",
			filePat:        "getTextsFile",
			customPat:      "getCustomItem",
		}

		for _, tc := range cases {
			doc, err := buildSpec(m, nil, tc.lang)
			if err != nil {
				t.Fatalf("buildSpec(%s): %v", tc.lang, err)
			}

			if len(doc.Tags) != len(tc.wantTags) {
				t.Fatalf("lang %s: len(doc.Tags) = %d, want %d (%#v)", tc.lang, len(doc.Tags), len(tc.wantTags), doc.Tags)
			}
			for i, wantTag := range tc.wantTags {
				gotTag := doc.Tags[i]
				if gotTag.Name != wantTag.Name || gotTag.Description != wantTag.Description {
					t.Errorf("lang %s: doc.Tags[%d] = %#v, want %#v", tc.lang, i, gotTag, wantTag)
				}
				if gotTag.ExternalDocs == nil || gotTag.ExternalDocs.URL != wantTag.ExternalDocs.URL {
					t.Errorf("lang %s: doc.Tags[%d].ExternalDocs = %#v, want %#v", tc.lang, i, gotTag.ExternalDocs, wantTag.ExternalDocs)
				}
			}

			for pat, wantOpID := range wantOpIDs {
				op := doc.Paths[pat].Get
				if op == nil {
					t.Fatalf("lang %s: missing GET operation for %s", tc.lang, pat)
				}
				if len(op.Tags) != 1 || op.Tags[0] != tc.wantOpTag[pat] {
					t.Errorf("lang %s: %s op.Tags = %#v, want [%q]", tc.lang, pat, op.Tags, tc.wantOpTag[pat])
				}
				if op.Summary != tc.wantSummary[pat] {
					t.Errorf("lang %s: %s op.Summary = %q, want %q", tc.lang, pat, op.Summary, tc.wantSummary[pat])
				}
				if op.OperationID != wantOpID {
					t.Errorf("lang %s: %s op.OperationID = %q, want %q", tc.lang, pat, op.OperationID, wantOpID)
				}
			}

			b, err := json.Marshal(doc)
			if err != nil {
				t.Fatalf("lang %s: json.Marshal(doc): %v", tc.lang, err)
			}
			var raw map[string]any
			if err := json.Unmarshal(b, &raw); err != nil {
				t.Fatalf("lang %s: json.Unmarshal: %v", tc.lang, err)
			}
			rawTags, ok := raw["tags"].([]any)
			if !ok || len(rawTags) != len(tc.wantTags) {
				t.Fatalf("lang %s: JSON tags = %#v, want %d items", tc.lang, raw["tags"], len(tc.wantTags))
			}
			rawPaths, _ := raw["paths"].(map[string]any)
			rawItemPath, _ := rawPaths[itemPat.String()].(map[string]any)
			rawItemGet, _ := rawItemPath["get"].(map[string]any)
			if rawItemGet["operationId"] != "getTextsItem" || rawItemGet["summary"] != tc.wantSummary[itemPat] {
				t.Errorf("lang %s: JSON item get = %#v", tc.lang, rawItemGet)
			}
		}
	})

	t.Run("standalone parameterized resource falls back to itself for tag", func(t *testing.T) {
		orphanPat := routepath.MustTemplate("/items/{id}")
		orphanRes := mustRes(orphanPat, map[routepath.Param]schema.Schema{routepath.MustParam("id"): schema.New(schema.String)}, "Item", "Eintrag", "Item desc", "Eintrag desc", nil, routepath.MustPath("/docs/items/item"))
		doc, err := buildSpec(meta.NewMeta(meta.Config{}, meta.Resources{orphanPat: orphanRes}), nil, language.English)
		if err != nil {
			t.Fatalf("buildSpec(orphan): %v", err)
		}
		if len(doc.Tags) != 1 || doc.Tags[0].Name != "Item" {
			t.Fatalf("doc.Tags = %#v, want single tag Item", doc.Tags)
		}
		op := doc.Paths[orphanPat].Get
		if op == nil || len(op.Tags) != 1 || op.Tags[0] != "Item" || op.OperationID != "getItemsItem" {
			t.Fatalf("orphan GET = %#v", op)
		}
	})

	t.Run("errors on colliding operationId across distinct DocPaths", func(t *testing.T) {
		p1 := routepath.MustPath("/foo-bar")
		p2 := routepath.MustPath("/foo/bar")
		m := meta.NewMeta(meta.Config{}, meta.Resources{
			p1: mustRes(p1, nil, "FooBar", "FooBar", "FooBar desc", "FooBar desc", nil, routepath.MustPath("/docs/foo-bar")),
			p2: mustRes(p2, nil, "Foo Bar", "Foo Bar", "Foo Bar desc", "Foo Bar desc", nil, routepath.MustPath("/docs/foo/bar")),
		})
		if _, err := buildSpec(m, nil, language.English); err == nil {
			t.Fatal("buildSpec expected error on colliding operationId, got nil")
		}
	})
}

func TestGetResponses(t *testing.T) {
	t.Run("event-stream emits 204 with headers and no content; non-SSE omits 204", func(t *testing.T) {
		sseGet := meta.Get{
			Responses: meta.Responses{
				{Type: mediatype.TextEventStream, CacheControl: cache.NoCache},
				{Type: mediatype.HTML},
			},
			CacheControl: cache.NoStore,
		}
		components := newComponents()
		gotSSE := getResponses(sseGet, &components, language.English)
		resp204, ok := gotSSE["204"]
		if !ok {
			t.Fatalf("expected 204 response for event-stream, got keys %v", gotSSE)
		}
		if want := "No further events (event stream ended)"; resp204.Description != want {
			t.Errorf("204 description = %q, want %q", resp204.Description, want)
		}
		if len(resp204.Content) != 0 {
			t.Errorf("204 unexpectedly has content: %#v", resp204.Content)
		}
		if _, hasLink := resp204.Headers["Link"]; !hasLink {
			t.Errorf("204 missing Link header: %#v", resp204.Headers)
		}
		if _, hasETag := resp204.Headers["ETag"]; hasETag {
			t.Errorf("CacheNoStore 204 unexpectedly includes ETag header: %#v", resp204.Headers)
		}

		nonSSE := meta.Get{
			Responses: meta.Responses{{Type: mediatype.HTML}},
		}
		componentsNonSSE := newComponents()
		gotNonSSE := getResponses(nonSSE, &componentsNonSSE, language.English)
		if _, has204 := gotNonSSE["204"]; has204 {
			t.Errorf("non-SSE response unexpectedly includes 204")
		}
	})

	t.Run("derives 422 from required or constrained query params only", func(t *testing.T) {
		optionalStringGet := meta.Get{
			Responses: meta.Responses{{Type: mediatype.HTML}},
			QueryParams: []meta.QueryParam{
				{Name: "download", Schema: schema.New(schema.String)},
			},
		}
		c1 := newComponents()
		r1 := getResponses(optionalStringGet, &c1, language.English)
		if _, has422 := r1["422"]; has422 {
			t.Errorf("optional unconstrained string query param unexpectedly emitted 422")
		}

		constrainedCases := []struct {
			name string
			qp   meta.QueryParam
		}{
			{
				name: "uri-reference format",
				qp:   meta.QueryParam{Name: "source", Schema: schema.From(routepath.Path{})},
			},
			{
				name: "integer param",
				qp:   meta.QueryParam{Name: "limit", Schema: schema.New(schema.Integer).WithMinimum(1)},
			},
			{
				name: "required unconstrained string",
				qp:   meta.QueryParam{Name: "q", Schema: schema.New(schema.String), Required: true},
			},
		}

		for _, tc := range constrainedCases {
			t.Run(tc.name, func(t *testing.T) {
				c := newComponents()
				got := getResponses(meta.Get{
					Responses:   meta.Responses{{Type: mediatype.HTML}},
					QueryParams: []meta.QueryParam{tc.qp},
				}, &c, language.English)
				resp422, ok := got["422"]
				if !ok {
					t.Fatalf("expected 422 response for %s", tc.name)
				}
				if want := transport.ProblemsErrorsSchema(language.English).Description; resp422.Description != want {
					t.Errorf("422 description = %q, want %q", resp422.Description, want)
				}
				mt, ok := resp422.Content[mediatype.ProblemJSON.String()]
				if !ok {
					t.Fatalf("422 missing %s content: %#v", mediatype.ProblemJSON, resp422.Content)
				}
				b, err := json.Marshal(mt.Schema)
				if err != nil {
					t.Fatalf("json.Marshal(mt.Schema): %v", err)
				}
				if want := `{"$ref":"#/components/schemas/ProblemsErrors"}`; string(b) != want {
					t.Errorf("422 schema JSON = %s, want %s", string(b), want)
				}
			})
		}
	})

	t.Run("explicit Get.Errors emits 409 and overrides derived 422", func(t *testing.T) {
		custom422Path := routepath.MustPath("/docs/problems/custom-validation")
		get := meta.Get{
			Responses: meta.Responses{{Type: mediatype.HTML}},
			QueryParams: []meta.QueryParam{
				{Name: "limit", Schema: schema.New(schema.Integer)},
			},
			Errors: map[int]meta.Error{
				http.StatusConflict: {
					Schema:      transport.ProblemErrorsPath,
					Description: func(language.Tag) string { return "Text still processing" },
				},
				http.StatusUnprocessableEntity: {
					Schema:      custom422Path,
					Description: func(language.Tag) string { return "Custom 422 description" },
				},
			},
		}

		c := newComponents()
		got := getResponses(get, &c, language.English)

		resp409, ok := got["409"]
		if !ok {
			t.Fatalf("expected 409 response, got %#v", got)
		}
		if resp409.Description != "Text still processing" {
			t.Errorf("409 description = %q, want %q", resp409.Description, "Text still processing")
		}
		b409, err := json.Marshal(resp409.Content[mediatype.ProblemJSON.String()].Schema)
		if err != nil {
			t.Fatalf("json.Marshal(409 schema): %v", err)
		}
		if want := `{"$ref":"#/components/schemas/ProblemsErrors"}`; string(b409) != want {
			t.Errorf("409 schema JSON = %s, want %s", string(b409), want)
		}

		resp422, ok := got["422"]
		if !ok {
			t.Fatalf("expected 422 response")
		}
		if resp422.Description != "Custom 422 description" {
			t.Errorf("overridden 422 description = %q, want %q", resp422.Description, "Custom 422 description")
		}
		b422, err := json.Marshal(resp422.Content[mediatype.ProblemJSON.String()].Schema)
		if err != nil {
			t.Fatalf("json.Marshal(422 schema): %v", err)
		}
		if want := `{"$ref":"#/components/schemas/ProblemsCustomValidation"}`; string(b422) != want {
			t.Errorf("overridden 422 schema JSON = %s, want %s", string(b422), want)
		}
	})

	t.Run("supportsConditionalGet respects per-response CacheControl and ignores SSE", func(t *testing.T) {
		allNoStore := meta.Get{
			Responses: meta.Responses{
				{Type: mediatype.HTML, CacheControl: cache.NoStore},
				{Type: mediatype.JSON, CacheControl: cache.NoStore},
			},
		}
		if supportsConditionalGet(allNoStore) {
			t.Errorf("all per-response NoStore unexpectedly supported conditional GET")
		}

		noStoreDefaultWithHTMLNoCache := meta.Get{
			Responses: meta.Responses{
				{Type: mediatype.HTML, CacheControl: cache.NoCache},
				{Type: mediatype.JSON},
			},
			CacheControl: cache.NoStore,
		}
		if !supportsConditionalGet(noStoreDefaultWithHTMLNoCache) {
			t.Errorf("HTML NoCache override under NoStore default should support conditional GET")
		}

		sseOnlyNoCache := meta.Get{
			Responses: meta.Responses{
				{Type: mediatype.TextEventStream, CacheControl: cache.NoCache},
				{Type: mediatype.HTML},
			},
			CacheControl: cache.NoStore,
		}
		if supportsConditionalGet(sseOnlyNoCache) {
			t.Errorf("SSE NoCache with NoStore non-SSE should not support conditional GET")
		}
	})
}

func TestGetLinks(t *testing.T) {
	bilingual := func(en, de string) func(language.Tag) string {
		return func(tag language.Tag) string {
			if tag == language.German {
				return de
			}
			return en
		}
	}
	getHTML := meta.Get{Responses: meta.Responses{{Type: mediatype.HTML}}}
	mustRes := func(pat routepath.Pattern, pathParams map[routepath.Param]schema.Schema, title string, get meta.Get, links meta.Links, docPath routepath.Path) *meta.Resource {
		t.Helper()
		res, err := meta.NewResource(pat, pathParams, bilingual(title, title), bilingual(title+" desc", title+" desc"), get, links, meta.ResourceConfig{DocPath: docPath})
		if err != nil {
			t.Fatalf("NewResource(%s): %v", pat, err)
		}
		return res
	}

	rootPat := routepath.MustPath("/")
	collectionPat := routepath.MustPath("/texts")
	itemPat := routepath.MustTemplate("/texts/{textID}")
	filePat := routepath.MustTemplate("/texts/{textID}/file")
	deleteFormPat := routepath.MustTemplate("/texts/{textID}/delete")
	suggestionsPat := routepath.MustPath("/suggestions")
	idParams := map[routepath.Param]schema.Schema{routepath.MustParam("textID"): schema.New(schema.String)}

	m := meta.NewMeta(meta.Config{}, meta.Resources{
		rootPat: mustRes(rootPat, nil, "Home", getHTML, meta.Links{
			meta.NewPathLink(weblinking.ServiceDoc, routepath.MustPath("/docs"), bilingual("Docs", "Doku"), bilingual("Service doc", "Doku")),
			meta.NewMetaLink(weblinking.Collection, collectionPat, bilingual("All texts", "Alle Texte")),
		}, routepath.MustPath("/docs/home")),
		collectionPat: mustRes(collectionPat, nil, "Texts", getHTML, meta.Links{
			meta.NewMetaLink(weblinking.Up, rootPat, bilingual("Home", "Startseite")),
			meta.NewMetaLink(weblinking.Item, itemPat, bilingual("Single text", "Einzelner Text")),
		}, routepath.MustPath("/docs/texts")),
		itemPat: mustRes(itemPat, idParams, "Text item", getHTML, meta.Links{
			meta.NewMetaLink(weblinking.Collection, collectionPat, bilingual("Collection", "Sammlung")),
			meta.NewMetaLink(weblinking.Enclosure, filePat, bilingual("Text file", "Textdatei")),
			meta.NewMetaLink(weblinking.Rel("http://example.com/docs/rels/delete-form"), deleteFormPat, bilingual("Delete form", "Löschformular")),
			meta.NewMetaLink(weblinking.Search, suggestionsPat, bilingual("Search this text", "Diesen Text durchsuchen")).WithSelfAsQuery("source").Conditional(),
		}, routepath.MustPath("/docs/texts/item")),
		filePat: mustRes(filePat, idParams, "File", getHTML, meta.Links{
			meta.NewMetaLink(weblinking.Up, itemPat, bilingual("Text item", "Text")),
		}, routepath.MustPath("/docs/texts/file")),
		deleteFormPat: mustRes(deleteFormPat, idParams, "Delete", getHTML, meta.Links{
			meta.NewMetaLink(weblinking.Up, itemPat, bilingual("Text item", "Text")),
		}, routepath.MustPath("/docs/texts/delete-form")),
		suggestionsPat: mustRes(suggestionsPat, nil, "Suggestions", meta.Get{
			Responses: meta.Responses{{Type: mediatype.HTML}},
			QueryParams: []meta.QueryParam{
				{Name: "source", Schema: schema.From(routepath.Path{}), Description: bilingual("Source", "Quelle"), Accepts: []routepath.Pattern{itemPat}},
			},
		}, meta.Links{
			meta.NewMetaLink(weblinking.Up, rootPat, bilingual("Home", "Startseite")),
		}, routepath.MustPath("/docs/suggestions")),
	})

	doc, err := buildSpec(m, nil, language.English)
	if err != nil {
		t.Fatalf("buildSpec: %v", err)
	}

	validOpIDs := make(map[string]bool)
	for _, pi := range doc.Paths {
		if pi.Get != nil {
			validOpIDs[pi.Get.OperationID] = true
		}
	}

	itemLinks := doc.Paths[itemPat].Get.Responses["200"].Links
	if len(itemLinks) != 4 {
		t.Fatalf("len(itemLinks) = %d, want 4: %#v", len(itemLinks), itemLinks)
	}
	searchLink, ok := itemLinks["search"]
	if !ok || searchLink.OperationID != "getSuggestions" || searchLink.Parameters["source"] != "/texts/{$request.path.textID}" || searchLink.Description != "Search this text" {
		t.Errorf("search link = %#v", searchLink)
	}
	enclosureLink, ok := itemLinks["enclosure"]
	if !ok || enclosureLink.OperationID != "getTextsFile" || enclosureLink.Parameters["textID"] != "$request.path.textID" {
		t.Errorf("enclosure link = %#v", enclosureLink)
	}
	deleteLink, ok := itemLinks["delete-form"]
	if !ok || deleteLink.OperationID != "getTextsDeleteForm" || deleteLink.Parameters["textID"] != "$request.path.textID" {
		t.Errorf("delete-form link = %#v", deleteLink)
	}

	if rootLinks := doc.Paths[rootPat].Get.Responses["200"].Links; rootLinks != nil {
		if _, hasExternal := rootLinks["service-doc"]; hasExternal {
			t.Errorf("root unexpectedly emitted external link in OpenAPI links: %#v", rootLinks["service-doc"])
		}
	}

	colLinks := doc.Paths[collectionPat].Get.Responses["200"].Links
	if _, hasItem := colLinks["item"]; hasItem {
		t.Errorf("collection unexpectedly emitted fan-out item link: %#v", colLinks["item"])
	}
	if upLink, ok := colLinks["up"]; !ok || upLink.OperationID != "getHome" || len(upLink.Parameters) != 0 {
		t.Errorf("collection up link = %#v", upLink)
	}

	for pat, pi := range doc.Paths {
		for status, resp := range pi.Get.Responses {
			for name, l := range resp.Links {
				if !validOpIDs[l.OperationID] {
					t.Errorf("%s status %s link %s references unknown operationId %q", pat, status, name, l.OperationID)
				}
			}
		}
	}
}

func TestPostResponses(t *testing.T) {
	textFn := func(s string) func(language.Tag) string {
		return func(language.Tag) string { return s }
	}
	reqSchema := func(langTag language.Tag) schema.Root {
		return schema.NewRoot(routepath.MustPath("/docs/schemas/test-req"), map[string]schema.Schema{
			"name": schema.New(schema.String),
		})
	}
	itemSchema := func(langTag language.Tag) schema.Root {
		return schema.NewRoot(routepath.MustPath("/docs/schemas/test-item"), map[string]schema.Schema{
			"name": schema.New(schema.String),
		})
	}

	collectionPat := routepath.MustPath("/texts")
	itemPat := routepath.MustTemplate("/texts/{textID}")
	deletePat := routepath.MustTemplate("/texts/{textID}/delete")
	idParams := map[routepath.Param]schema.Schema{routepath.MustParam("textID"): schema.New(schema.String)}

	itemRes, err := meta.NewResource(
		itemPat,
		idParams,
		textFn("Text item"),
		textFn("Text item desc"),
		meta.Get{
			Responses: meta.Responses{
				{Type: mediatype.HTML},
				{Type: mediatype.JSON, Schema: itemSchema, EtagStrong: true},
			},
			CacheControl: cache.NoCache,
		},
		nil,
		meta.ResourceConfig{
			DocPath:         routepath.MustPath("/docs/texts/item"),
			ModifiedSuccess: textFn("Text updated"),
			Post: &meta.Post{
				Requests: map[mediatype.Type]schema.RootFunc{
					mediatype.MultipartForm: reqSchema,
				},
				MaxContentSize: 1024,
				Preferences: prefer.Preferences{
					prefer.ReturnMinimal,
					prefer.ReturnRepresentation,
				},
				SuccessStatus:        http.StatusOK,
				PreconditionRequired: true,
			},
		},
	)
	if err != nil {
		t.Fatalf("NewResource(item): %v", err)
	}

	collectionRes, err := meta.NewResource(
		collectionPat,
		nil,
		textFn("Texts"),
		textFn("Texts desc"),
		meta.Get{
			Responses:    meta.Responses{{Type: mediatype.HTML}},
			CacheControl: cache.NoCache,
		},
		nil,
		meta.ResourceConfig{
			DocPath:         routepath.MustPath("/docs/texts"),
			ModifiedSuccess: textFn("Text created"),
			Post: &meta.Post{
				Requests: map[mediatype.Type]schema.RootFunc{
					mediatype.MultipartForm: reqSchema,
				},
				MaxContentSize: 1024,
				Preferences: prefer.Preferences{
					prefer.ReturnMinimal,
					prefer.ReturnRepresentation,
				},
				SuccessStatus: http.StatusCreated,
				Resource:      itemPat,
			},
		},
	)
	if err != nil {
		t.Fatalf("NewResource(collection): %v", err)
	}

	deleteRes, err := meta.NewResource(
		deletePat,
		idParams,
		textFn("Delete text"),
		textFn("Delete text desc"),
		meta.Get{
			Responses:    meta.Responses{{Type: mediatype.HTML}},
			CacheControl: cache.NoCache,
		},
		nil,
		meta.ResourceConfig{
			DocPath:         routepath.MustPath("/docs/texts/delete-form"),
			ModifiedSuccess: textFn("Text deleted"),
			Post: &meta.Post{
				Requests: map[mediatype.Type]schema.RootFunc{
					mediatype.URLEncoded: nil,
				},
				MaxContentSize:       256,
				SuccessStatus:        http.StatusNoContent,
				Resource:             itemPat,
				PreconditionRequired: true,
			},
		},
	)
	if err != nil {
		t.Fatalf("NewResource(delete): %v", err)
	}

	m := meta.NewMeta(meta.Config{}, meta.Resources{
		collectionPat: collectionRes,
		itemPat:       itemRes,
		deletePat:     deleteRes,
	})

	t.Run("201 Created targeting separate item resource", func(t *testing.T) {
		components := newComponents()
		got := postResponses(m, collectionRes, &components, language.English)

		resp201, ok := got["201"]
		if !ok {
			t.Fatalf("missing 201 response: %#v", got)
		}
		if resp201.Description != "Text created" {
			t.Errorf("201 description = %q, want %q", resp201.Description, "Text created")
		}
		for _, h := range []string{"Location", "Content-Location", "ETag", "Link", "Preference-Applied"} {
			if _, ok := resp201.Headers[h]; !ok {
				t.Errorf("201 missing header %q: %#v", h, resp201.Headers)
			}
		}
		if resp201.Headers["Location"].Ref != "#/components/headers/Location" {
			t.Errorf("Location ref = %q, want #/components/headers/Location", resp201.Headers["Location"].Ref)
		}
		if resp201.Headers["Content-Location"].Ref != "#/components/headers/Content-Location" {
			t.Errorf("Content-Location ref = %q, want #/components/headers/Content-Location", resp201.Headers["Content-Location"].Ref)
		}
		if locComp := components.Headers["Location"]; locComp.Schema.Format != schema.FormatURIReference {
			t.Errorf("components.Headers[Location].Schema.Format = %q, want %q", locComp.Schema.Format, schema.FormatURIReference)
		}
		if _, ok := resp201.Content[mediatype.JSON.String()]; !ok {
			t.Errorf("201 missing target item JSON content: %#v", resp201.Content)
		}
		if _, ok := resp201.Content[mediatype.HTML.Essence()]; !ok {
			t.Errorf("201 missing target item HTML content: %#v", resp201.Content)
		}

		if _, ok := got["422"]; !ok {
			t.Errorf("missing 422 response")
		}
		for _, unexpected := range []string{"204", "412", "428"} {
			if _, ok := got[unexpected]; ok {
				t.Errorf("unexpected %s response", unexpected)
			}
		}
	})

	t.Run("200 OK targeting self with return=minimal and preconditions", func(t *testing.T) {
		components := newComponents()
		got := postResponses(m, itemRes, &components, language.English)

		resp200, ok := got["200"]
		if !ok {
			t.Fatalf("missing 200 response: %#v", got)
		}
		if resp200.Description != "Text updated" {
			t.Errorf("200 description = %q, want %q", resp200.Description, "Text updated")
		}
		for _, h := range []string{"ETag", "Link", "Preference-Applied"} {
			if _, ok := resp200.Headers[h]; !ok {
				t.Errorf("200 missing header %q", h)
			}
		}
		for _, unexpected := range []string{"Location", "Content-Location"} {
			if _, ok := resp200.Headers[unexpected]; ok {
				t.Errorf("200 unexpectedly includes header %q", unexpected)
			}
		}
		if _, ok := resp200.Content[mediatype.JSON.String()]; !ok {
			t.Errorf("200 missing JSON content: %#v", resp200.Content)
		}

		resp204, ok := got["204"]
		if !ok {
			t.Fatalf("missing 204 response for return=minimal")
		}
		if resp204.Description != "Text updated" {
			t.Errorf("204 description = %q, want %q", resp204.Description, "Text updated")
		}
		if len(resp204.Content) != 0 {
			t.Errorf("204 unexpectedly has content: %#v", resp204.Content)
		}
		for _, h := range []string{"Link", "Preference-Applied"} {
			if _, ok := resp204.Headers[h]; !ok {
				t.Errorf("204 missing header %q", h)
			}
		}
		if _, hasETag := resp204.Headers["ETag"]; hasETag {
			t.Errorf("204 unexpectedly includes ETag header")
		}

		for _, code := range []string{"412", "422", "428"} {
			if _, ok := got[code]; !ok {
				t.Errorf("missing %s response", code)
			}
		}
		b412, err := json.Marshal(got["412"].Content[mediatype.ProblemJSON.String()].Schema)
		if err != nil {
			t.Fatalf("json.Marshal(412 schema): %v", err)
		}
		if string(b412) != `{"$ref":"#/components/schemas/ProblemsGeneric"}` {
			t.Errorf("412 schema = %s, want #/components/schemas/ProblemsGeneric", string(b412))
		}
	})

	t.Run("204 No Content without request schema", func(t *testing.T) {
		components := newComponents()
		got := postResponses(m, deleteRes, &components, language.English)

		resp204, ok := got["204"]
		if !ok {
			t.Fatalf("missing 204 response: %#v", got)
		}
		if resp204.Description != "Text deleted" {
			t.Errorf("204 description = %q, want %q", resp204.Description, "Text deleted")
		}
		if len(resp204.Content) != 0 {
			t.Errorf("204 unexpectedly has content: %#v", resp204.Content)
		}
		if len(resp204.Headers) != 1 || resp204.Headers["Link"].Ref != "#/components/headers/Link" {
			t.Errorf("204 headers = %#v, want only Link ref", resp204.Headers)
		}
		for _, code := range []string{"412", "428"} {
			if _, ok := got[code]; !ok {
				t.Errorf("missing %s response", code)
			}
		}
		if _, ok := got["422"]; ok {
			t.Errorf("unexpected 422 response when request schema is nil")
		}
	})

	t.Run("204 No Content with preferences emits Preference-Applied", func(t *testing.T) {
		prefDeleteRes, err := meta.NewResource(
			routepath.MustTemplate("/items/{id}/action"),
			map[routepath.Param]schema.Schema{routepath.MustParam("id"): schema.New(schema.String)},
			textFn("Action"),
			textFn("Action desc"),
			meta.Get{Responses: meta.Responses{{Type: mediatype.HTML}}},
			nil,
			meta.ResourceConfig{
				DocPath:         routepath.MustPath("/docs/items/action"),
				ModifiedSuccess: textFn("Done"),
				Post: &meta.Post{
					Requests:       map[mediatype.Type]schema.RootFunc{mediatype.URLEncoded: nil},
					MaxContentSize: 256,
					Preferences:    prefer.Preferences{prefer.HandlingLenient},
					SuccessStatus:  http.StatusNoContent,
				},
			},
		)
		if err != nil {
			t.Fatalf("NewResource(prefDeleteRes): %v", err)
		}
		components := newComponents()
		got := postResponses(meta.NewMeta(meta.Config{}, meta.Resources{prefDeleteRes.Pattern(): prefDeleteRes}), prefDeleteRes, &components, language.English)
		resp204 := got["204"]
		for _, h := range []string{"Link", "Preference-Applied"} {
			if _, ok := resp204.Headers[h]; !ok {
				t.Errorf("204 missing header %q", h)
			}
		}
	})
}

func TestPostParams(t *testing.T) {
	t.Run("neither precondition nor preferences returns nil", func(t *testing.T) {
		c := newComponents()
		if got := postParams(&meta.Post{}, &c); got != nil {
			t.Errorf("postParams = %#v, want nil", got)
		}
		if len(c.Parameters) != 0 {
			t.Errorf("components.Parameters = %#v, want empty", c.Parameters)
		}
	})

	t.Run("precondition only emits If-Match ref", func(t *testing.T) {
		c := newComponents()
		got := postParams(&meta.Post{PreconditionRequired: true}, &c)
		if len(got) != 1 || got[0].Ref != "#/components/parameters/If-Match" {
			t.Fatalf("got = %#v, want single If-Match ref", got)
		}
		comp := c.Parameters["If-Match"]
		if comp.Name != "If-Match" || comp.In != "header" || !comp.Required || comp.Schema.Type != schema.String {
			t.Errorf("components.Parameters[If-Match] = %#v", comp)
		}
	})

	t.Run("preferences only emits inline Prefer header with enum", func(t *testing.T) {
		c := newComponents()
		got := postParams(&meta.Post{
			Preferences: prefer.Preferences{prefer.ReturnMinimal, prefer.ReturnRepresentation},
		}, &c)
		if len(got) != 1 {
			t.Fatalf("len(got) = %d, want 1 (%#v)", len(got), got)
		}
		p := got[0]
		if p.Ref != "" || p.Name != "Prefer" || p.In != "header" || p.Required {
			t.Errorf("Prefer param = %#v", p)
		}
		if p.Schema.Type != schema.Array || p.Schema.Items == nil || p.Schema.Items.Type != schema.String {
			t.Fatalf("Prefer schema = %#v, want array of string", p.Schema)
		}
		if len(p.Schema.Items.Enum) != 2 || p.Schema.Items.Enum[0] != "return=minimal" || p.Schema.Items.Enum[1] != "return=representation" {
			t.Errorf("Prefer items.enum = %#v", p.Schema.Items.Enum)
		}
	})

	t.Run("both precondition and preferences", func(t *testing.T) {
		c := newComponents()
		got := postParams(&meta.Post{
			PreconditionRequired: true,
			Preferences:          prefer.Preferences{prefer.ReturnMinimal},
		}, &c)
		if len(got) != 2 || got[0].Ref != "#/components/parameters/If-Match" || got[1].Name != "Prefer" {
			t.Errorf("got = %#v", got)
		}
	})
}

func TestMultipartEncoding(t *testing.T) {
	t.Run("emits only fields with ContentMediaType", func(t *testing.T) {
		root := schema.NewRoot(routepath.MustPath("/docs/schemas/mp"), map[string]schema.Schema{
			"name": schema.New(schema.String),
			"text": schema.New(schema.String),
			"file": schema.New(schema.String).WithContentMediaType(mediatype.TextPlain),
		})
		enc := multipartEncoding(root)
		if len(enc) != 1 {
			t.Fatalf("len(enc) = %d, want 1 (%#v)", len(enc), enc)
		}
		if enc["file"].ContentType != mediatype.TextPlain.String() {
			t.Errorf("enc[file] = %#v, want contentType %q", enc["file"], mediatype.TextPlain.String())
		}
	})

	t.Run("returns nil when no field has ContentMediaType", func(t *testing.T) {
		root := schema.NewRoot(routepath.MustPath("/docs/schemas/mp-empty"), map[string]schema.Schema{
			"name": schema.New(schema.String),
		})
		if enc := multipartEncoding(root); enc != nil {
			t.Errorf("multipartEncoding = %#v, want nil", enc)
		}
	})
}

func TestPostRequestBody(t *testing.T) {
	t.Run("multipart form with schema and file encoding", func(t *testing.T) {
		reqSchema := func(language.Tag) schema.Root {
			return schema.NewRoot(routepath.MustPath("/docs/schemas/texts/create"), map[string]schema.Schema{
				"name": schema.New(schema.String),
				"file": schema.New(schema.String).WithContentMediaType(mediatype.TextPlain),
			})
		}
		rb := postRequestBody(&meta.Post{
			Requests: map[mediatype.Type]schema.RootFunc{
				mediatype.MultipartForm: reqSchema,
			},
		}, language.English)
		if !rb.Required {
			t.Errorf("Required = false, want true")
		}
		mt, ok := rb.Content[mediatype.MultipartForm.String()]
		if !ok {
			t.Fatalf("missing %s content: %#v", mediatype.MultipartForm, rb.Content)
		}
		b, err := json.Marshal(mt.Schema)
		if err != nil {
			t.Fatalf("json.Marshal(schema): %v", err)
		}
		if string(b) != `{"$ref":"#/components/schemas/TextsCreate"}` {
			t.Errorf("schema = %s, want #/components/schemas/TextsCreate", string(b))
		}
		if len(mt.Encoding) != 1 || mt.Encoding["file"].ContentType != mediatype.TextPlain.String() {
			t.Errorf("encoding = %#v, want only file: %q", mt.Encoding, mediatype.TextPlain.String())
		}
	})

	t.Run("url-encoded form with nil schema", func(t *testing.T) {
		rb := postRequestBody(&meta.Post{
			Requests: map[mediatype.Type]schema.RootFunc{
				mediatype.URLEncoded: nil,
			},
		}, language.English)
		if rb.Required {
			t.Errorf("Required = true, want false")
		}
		mt, ok := rb.Content[mediatype.URLEncoded.String()]
		if !ok {
			t.Fatalf("missing %s content: %#v", mediatype.URLEncoded, rb.Content)
		}
		if mt.Schema.Type != schema.Object {
			t.Errorf("schema.Type = %v, want object", mt.Schema.Type)
		}
		if len(mt.Encoding) != 0 {
			t.Errorf("unexpected encoding = %#v", mt.Encoding)
		}
	})
}

func TestDeleteParams(t *testing.T) {
	t.Run("no precondition returns nil", func(t *testing.T) {
		c := newComponents()
		if got := deleteParams(&meta.Delete{}, &c); got != nil {
			t.Errorf("deleteParams = %#v, want nil", got)
		}
		if len(c.Parameters) != 0 {
			t.Errorf("components.Parameters = %#v, want empty", c.Parameters)
		}
	})

	t.Run("precondition required emits If-Match ref", func(t *testing.T) {
		c := newComponents()
		got := deleteParams(&meta.Delete{PreconditionRequired: true}, &c)
		if len(got) != 1 || got[0].Ref != "#/components/parameters/If-Match" {
			t.Fatalf("got = %#v, want single If-Match ref", got)
		}
		comp := c.Parameters["If-Match"]
		if comp.Name != "If-Match" || comp.In != "header" || !comp.Required || comp.Schema.Type != schema.String {
			t.Errorf("components.Parameters[If-Match] = %#v", comp)
		}
	})
}

func TestDeleteResponses(t *testing.T) {
	textFn := func(s string) func(language.Tag) string {
		return func(language.Tag) string { return s }
	}
	makeRes := func(precond bool) *meta.Resource {
		t.Helper()
		res, err := meta.NewResource(
			routepath.MustTemplate("/texts/{textID}"),
			map[routepath.Param]schema.Schema{routepath.MustParam("textID"): schema.New(schema.String)},
			textFn("Text item"),
			textFn("Text item desc"),
			meta.Get{Responses: meta.Responses{{Type: mediatype.HTML}}},
			nil,
			meta.ResourceConfig{
				DocPath: routepath.MustPath("/docs/texts/item"),
				Delete: &meta.Delete{
					Redirect:             routepath.MustPath("/texts"),
					PreconditionRequired: precond,
					Success:              textFn("Text deleted"),
				},
			},
		)
		if err != nil {
			t.Fatalf("NewResource: %v", err)
		}
		return res
	}

	t.Run("without precondition", func(t *testing.T) {
		c := newComponents()
		got := deleteResponses(makeRes(false).Delete, &c, language.English)
		if len(got) != 1 {
			t.Fatalf("len(got) = %d, want 1 (%#v)", len(got), got)
		}
		resp204, ok := got["204"]
		if !ok {
			t.Fatalf("missing 204 response")
		}
		if resp204.Description != "Text deleted" {
			t.Errorf("204 description = %q, want %q", resp204.Description, "Text deleted")
		}
		if len(resp204.Content) != 0 {
			t.Errorf("204 unexpectedly has content: %#v", resp204.Content)
		}
		if len(resp204.Headers) != 1 || resp204.Headers["Link"].Ref != "#/components/headers/Link" {
			t.Errorf("204 headers = %#v, want only Link ref", resp204.Headers)
		}
	})

	t.Run("with precondition", func(t *testing.T) {
		c := newComponents()
		got := deleteResponses(makeRes(true).Delete, &c, language.English)
		if len(got) != 3 {
			t.Fatalf("len(got) = %d, want 3 (%#v)", len(got), got)
		}
		if _, ok := got["204"]; !ok {
			t.Errorf("missing 204 response")
		}
		for _, code := range []string{"412", "428"} {
			r, ok := got[code]
			if !ok {
				t.Errorf("missing %s response", code)
				continue
			}
			b, err := json.Marshal(r.Content[mediatype.ProblemJSON.String()].Schema)
			if err != nil {
				t.Fatalf("json.Marshal(%s schema): %v", code, err)
			}
			if string(b) != `{"$ref":"#/components/schemas/ProblemsGeneric"}` {
				t.Errorf("%s schema = %s, want #/components/schemas/ProblemsGeneric", code, string(b))
			}
		}
	})
}

func TestPutParams(t *testing.T) {
	t.Run("no precondition returns nil", func(t *testing.T) {
		c := newComponents()
		if got := putParams(&meta.Put{}, &c); got != nil {
			t.Errorf("putParams = %#v, want nil", got)
		}
		if len(c.Parameters) != 0 {
			t.Errorf("components.Parameters = %#v, want empty", c.Parameters)
		}
	})

	t.Run("precondition required emits If-Match ref", func(t *testing.T) {
		c := newComponents()
		got := putParams(&meta.Put{PreconditionRequired: true}, &c)
		if len(got) != 1 || got[0].Ref != "#/components/parameters/If-Match" {
			t.Fatalf("got = %#v, want single If-Match ref", got)
		}
		comp := c.Parameters["If-Match"]
		if comp.Name != "If-Match" || comp.In != "header" || !comp.Required || comp.Schema.Type != schema.String {
			t.Errorf("components.Parameters[If-Match] = %#v", comp)
		}
	})
}

func TestPutRequestBody(t *testing.T) {
	fileSchema := func(language.Tag) schema.Root {
		s := schema.New(schema.String)
		s.XConstraints = schema.Constraints{MaxBytes: 1024}
		return schema.NewRootFrom(routepath.MustPath("/docs/schemas/texts/item/file"), s)
	}
	rb := putRequestBody(meta.Get{
		Responses: meta.Responses{
			{Type: mediatype.TextPlain, Schema: fileSchema, EtagStrong: true},
		},
	}, language.English)
	if !rb.Required {
		t.Errorf("Required = false, want true")
	}
	if len(rb.Content) != 1 {
		t.Fatalf("len(Content) = %d, want 1 (%#v)", len(rb.Content), rb.Content)
	}
	mt, ok := rb.Content[mediatype.TextPlain.Essence()]
	if !ok {
		t.Fatalf("missing %s content: %#v", mediatype.TextPlain.Essence(), rb.Content)
	}
	b, err := json.Marshal(mt.Schema)
	if err != nil {
		t.Fatalf("json.Marshal(schema): %v", err)
	}
	if string(b) != `{"$ref":"#/components/schemas/TextsItemFile"}` {
		t.Errorf("schema = %s, want #/components/schemas/TextsItemFile", string(b))
	}
}

func TestPutResponses(t *testing.T) {
	textFn := func(s string) func(language.Tag) string {
		return func(language.Tag) string { return s }
	}
	fileSchema := func(language.Tag) schema.Root {
		s := schema.New(schema.String)
		s.XConstraints = schema.Constraints{MaxBytes: 1024}
		return schema.NewRootFrom(routepath.MustPath("/docs/schemas/texts/item/file"), s)
	}
	makeRes := func(precond bool) *meta.Resource {
		t.Helper()
		res, err := meta.NewResource(
			routepath.MustTemplate("/texts/{textID}/file"),
			map[routepath.Param]schema.Schema{routepath.MustParam("textID"): schema.New(schema.String)},
			textFn("File"),
			textFn("File desc"),
			meta.Get{
				Responses: meta.Responses{
					{Type: mediatype.TextPlain, Schema: fileSchema, EtagStrong: true},
				},
				CacheControl: cache.NoCache,
			},
			nil,
			meta.ResourceConfig{
				DocPath:         routepath.MustPath("/docs/texts/file"),
				ModifiedSuccess: textFn("File updated"),
				Put: &meta.Put{
					PreconditionRequired: precond,
				},
			},
		)
		if err != nil {
			t.Fatalf("NewResource: %v", err)
		}
		return res
	}

	t.Run("without precondition", func(t *testing.T) {
		c := newComponents()
		got := putResponses(makeRes(false), &c, language.English)
		if len(got) != 2 {
			t.Fatalf("len(got) = %d, want 2 (%#v)", len(got), got)
		}
		resp204, ok := got["204"]
		if !ok {
			t.Fatalf("missing 204 response")
		}
		if resp204.Description != "File updated" {
			t.Errorf("204 description = %q, want %q", resp204.Description, "File updated")
		}
		if len(resp204.Content) != 0 {
			t.Errorf("204 unexpectedly has content: %#v", resp204.Content)
		}
		if resp204.Headers["Link"].Ref != "#/components/headers/Link" || resp204.Headers["ETag"].Ref != "#/components/headers/ETag" {
			t.Errorf("204 headers = %#v, want Link and ETag refs", resp204.Headers)
		}
		resp422, ok := got["422"]
		if !ok {
			t.Fatalf("missing 422 response")
		}
		b422, err := json.Marshal(resp422.Content[mediatype.ProblemJSON.String()].Schema)
		if err != nil {
			t.Fatalf("json.Marshal(422 schema): %v", err)
		}
		if string(b422) != `{"$ref":"#/components/schemas/ProblemsErrors"}` {
			t.Errorf("422 schema = %s, want #/components/schemas/ProblemsErrors", string(b422))
		}
	})

	t.Run("with precondition", func(t *testing.T) {
		c := newComponents()
		got := putResponses(makeRes(true), &c, language.English)
		if len(got) != 4 {
			t.Fatalf("len(got) = %d, want 4 (%#v)", len(got), got)
		}
		for _, code := range []string{"204", "412", "422", "428"} {
			if _, ok := got[code]; !ok {
				t.Errorf("missing %s response", code)
			}
		}
		for _, code := range []string{"412", "428"} {
			b, err := json.Marshal(got[code].Content[mediatype.ProblemJSON.String()].Schema)
			if err != nil {
				t.Fatalf("json.Marshal(%s schema): %v", code, err)
			}
			if string(b) != `{"$ref":"#/components/schemas/ProblemsGeneric"}` {
				t.Errorf("%s schema = %s, want #/components/schemas/ProblemsGeneric", code, string(b))
			}
		}
	})
}

func TestPatchParams(t *testing.T) {
	t.Run("neither precondition nor preferences returns nil", func(t *testing.T) {
		c := newComponents()
		if got := patchParams(&meta.Patch{}, &c); got != nil {
			t.Errorf("patchParams = %#v, want nil", got)
		}
		if len(c.Parameters) != 0 {
			t.Errorf("components.Parameters = %#v, want empty", c.Parameters)
		}
	})

	t.Run("precondition only emits If-Match ref", func(t *testing.T) {
		c := newComponents()
		got := patchParams(&meta.Patch{PreconditionRequired: true}, &c)
		if len(got) != 1 || got[0].Ref != "#/components/parameters/If-Match" {
			t.Fatalf("got = %#v, want single If-Match ref", got)
		}
	})

	t.Run("preferences only emits inline Prefer header with enum", func(t *testing.T) {
		c := newComponents()
		got := patchParams(&meta.Patch{
			Preferences: prefer.Preferences{prefer.ReturnMinimal, prefer.HandlingLenient},
		}, &c)
		if len(got) != 1 {
			t.Fatalf("len(got) = %d, want 1 (%#v)", len(got), got)
		}
		p := got[0]
		if p.Ref != "" || p.Name != "Prefer" || p.In != "header" || p.Required {
			t.Errorf("Prefer param = %#v", p)
		}
		if p.Schema.Type != schema.Array || p.Schema.Items == nil || p.Schema.Items.Type != schema.String {
			t.Fatalf("Prefer schema = %#v, want array of string", p.Schema)
		}
		if len(p.Schema.Items.Enum) != 2 || p.Schema.Items.Enum[0] != "return=minimal" || p.Schema.Items.Enum[1] != "handling=lenient" {
			t.Errorf("Prefer items.enum = %#v", p.Schema.Items.Enum)
		}
	})

	t.Run("both precondition and preferences", func(t *testing.T) {
		c := newComponents()
		got := patchParams(&meta.Patch{
			PreconditionRequired: true,
			Preferences:          prefer.Preferences{prefer.ReturnMinimal},
		}, &c)
		if len(got) != 2 || got[0].Ref != "#/components/parameters/If-Match" || got[1].Name != "Prefer" {
			t.Errorf("got = %#v", got)
		}
	})
}

func TestPatchRequestBody(t *testing.T) {
	textFn := func(s string) func(language.Tag) string {
		return func(language.Tag) string { return s }
	}
	itemSchema := func(language.Tag) schema.Root {
		return schema.NewRoot(routepath.MustPath("/docs/schemas/texts/item"), map[string]schema.Schema{
			"name": schema.New(schema.String),
		})
	}

	t.Run("merge-patch with JSON GET schema derives MergePatch ref", func(t *testing.T) {
		res, err := meta.NewResource(
			routepath.MustTemplate("/texts/{textID}"),
			map[routepath.Param]schema.Schema{routepath.MustParam("textID"): schema.New(schema.String)},
			textFn("Text item"),
			textFn("Text item desc"),
			meta.Get{
				Responses: meta.Responses{
					{Type: mediatype.JSON, Schema: itemSchema, EtagStrong: true},
				},
			},
			nil,
			meta.ResourceConfig{
				DocPath:         routepath.MustPath("/docs/texts/item"),
				ModifiedSuccess: textFn("Text updated"),
				Patch: &meta.Patch{
					ContentTypes:   mediatype.Types{mediatype.MergePatchJSON},
					MaxContentSize: 1024,
				},
			},
		)
		if err != nil {
			t.Fatalf("NewResource: %v", err)
		}

		rb := patchRequestBody(res, language.English)
		if !rb.Required {
			t.Errorf("Required = false, want true")
		}
		mt, ok := rb.Content[mediatype.MergePatchJSON.String()]
		if !ok {
			t.Fatalf("missing %s content: %#v", mediatype.MergePatchJSON, rb.Content)
		}
		b, err := json.Marshal(mt.Schema)
		if err != nil {
			t.Fatalf("json.Marshal(schema): %v", err)
		}
		if string(b) != `{"$ref":"#/components/schemas/TextsItemMergePatch"}` {
			t.Errorf("schema = %s, want #/components/schemas/TextsItemMergePatch", string(b))
		}
	})

	t.Run("fallback to object schema when PatchSchema is nil", func(t *testing.T) {
		res, err := meta.NewResource(
			routepath.MustTemplate("/texts/{textID}"),
			map[routepath.Param]schema.Schema{routepath.MustParam("textID"): schema.New(schema.String)},
			textFn("Text item"),
			textFn("Text item desc"),
			meta.Get{
				Responses: meta.Responses{
					{Type: mediatype.HTML},
				},
			},
			nil,
			meta.ResourceConfig{
				DocPath:         routepath.MustPath("/docs/texts/item"),
				ModifiedSuccess: textFn("Text updated"),
				Patch: &meta.Patch{
					ContentTypes:   mediatype.Types{mediatype.JSON},
					MaxContentSize: 1024,
				},
			},
		)
		if err != nil {
			t.Fatalf("NewResource: %v", err)
		}

		rb := patchRequestBody(res, language.English)
		if !rb.Required {
			t.Errorf("Required = false, want true")
		}
		mt, ok := rb.Content[mediatype.JSON.String()]
		if !ok {
			t.Fatalf("missing %s content: %#v", mediatype.JSON, rb.Content)
		}
		if mt.Schema.Type != schema.Object {
			t.Errorf("schema.Type = %v, want object", mt.Schema.Type)
		}
	})
}

func TestPatchResponses(t *testing.T) {
	textFn := func(s string) func(language.Tag) string {
		return func(language.Tag) string { return s }
	}
	itemSchema := func(language.Tag) schema.Root {
		return schema.NewRoot(routepath.MustPath("/docs/schemas/texts/item"), map[string]schema.Schema{
			"name": schema.New(schema.String),
		})
	}
	makeRes := func(precond bool, prefs prefer.Preferences) *meta.Resource {
		t.Helper()
		res, err := meta.NewResource(
			routepath.MustTemplate("/texts/{textID}"),
			map[routepath.Param]schema.Schema{routepath.MustParam("textID"): schema.New(schema.String)},
			textFn("Text item"),
			textFn("Text item desc"),
			meta.Get{
				Responses: meta.Responses{
					{Type: mediatype.HTML},
					{Type: mediatype.JSON, Schema: itemSchema, EtagStrong: true},
				},
				CacheControl: cache.NoCache,
			},
			nil,
			meta.ResourceConfig{
				DocPath:         routepath.MustPath("/docs/texts/item"),
				ModifiedSuccess: textFn("Text updated"),
				Patch: &meta.Patch{
					ContentTypes:         mediatype.Types{mediatype.MergePatchJSON},
					MaxContentSize:       1024,
					Preferences:          prefs,
					PreconditionRequired: precond,
				},
			},
		)
		if err != nil {
			t.Fatalf("NewResource: %v", err)
		}
		return res
	}

	t.Run("without precondition or preferences", func(t *testing.T) {
		c := newComponents()
		got := patchResponses(makeRes(false, nil), &c, language.English)
		if len(got) != 2 {
			t.Fatalf("len(got) = %d, want 2 (%#v)", len(got), got)
		}
		resp200, ok := got["200"]
		if !ok {
			t.Fatalf("missing 200 response")
		}
		if resp200.Description != "Text updated" {
			t.Errorf("200 description = %q, want %q", resp200.Description, "Text updated")
		}
		if resp200.Headers["Link"].Ref != "#/components/headers/Link" || resp200.Headers["ETag"].Ref != "#/components/headers/ETag" {
			t.Errorf("200 headers = %#v, want Link and ETag refs", resp200.Headers)
		}
		if _, hasPref := resp200.Headers["Preference-Applied"]; hasPref {
			t.Errorf("200 unexpectedly includes Preference-Applied header")
		}
		if _, ok := resp200.Content[mediatype.JSON.String()]; !ok {
			t.Errorf("200 missing JSON content: %#v", resp200.Content)
		}
		if _, ok := got["422"]; !ok {
			t.Errorf("missing 422 response")
		}
		for _, unexpected := range []string{"204", "412", "428"} {
			if _, ok := got[unexpected]; ok {
				t.Errorf("unexpected %s response", unexpected)
			}
		}
	})

	t.Run("with precondition and return=minimal + handling=lenient", func(t *testing.T) {
		c := newComponents()
		got := patchResponses(makeRes(true, prefer.Preferences{prefer.ReturnMinimal, prefer.HandlingLenient}), &c, language.English)
		if len(got) != 5 {
			t.Fatalf("len(got) = %d, want 5 (%#v)", len(got), got)
		}
		resp200 := got["200"]
		for _, h := range []string{"Link", "ETag", "Preference-Applied"} {
			if _, ok := resp200.Headers[h]; !ok {
				t.Errorf("200 missing header %q", h)
			}
		}
		resp204, ok := got["204"]
		if !ok {
			t.Fatalf("missing 204 response")
		}
		if resp204.Description != "Text updated" {
			t.Errorf("204 description = %q, want %q", resp204.Description, "Text updated")
		}
		if len(resp204.Content) != 0 {
			t.Errorf("204 unexpectedly has content: %#v", resp204.Content)
		}
		for _, h := range []string{"Link", "Preference-Applied"} {
			if _, ok := resp204.Headers[h]; !ok {
				t.Errorf("204 missing header %q", h)
			}
		}
		if _, hasETag := resp204.Headers["ETag"]; hasETag {
			t.Errorf("204 unexpectedly includes ETag header")
		}
		for _, code := range []string{"412", "422", "428"} {
			if _, ok := got[code]; !ok {
				t.Errorf("missing %s response", code)
			}
		}
	})
}
