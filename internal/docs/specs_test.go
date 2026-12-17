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
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestSpecsOpenAPIInvariants(t *testing.T) {
	metaHome, err := home.Meta()
	if err != nil {
		t.Fatalf("home.Meta: %v", err)
	}
	metaSuggestions, err := suggestions.Meta()
	if err != nil {
		t.Fatalf("suggestions.Meta: %v", err)
	}

	metaTexts, err := texts.Meta()
	if err != nil {
		t.Fatalf("texts.Meta: %v", err)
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

	var firstLangOpIDs map[string]string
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
			if got := rec.Header().Get("Content-Type"); got != mediatypes.OpenAPIJSON.String() {
				t.Errorf("Content-Type = %q, want %q", got, mediatypes.OpenAPIJSON.String())
			}
			if got := rec.Header().Get("Content-Language"); got != langTag.String() {
				t.Errorf("Content-Language = %q, want %q", got, langTag.String())
			}
			etag := rec.Header().Get("ETag")
			if etag == "" {
				t.Fatalf("missing ETag header")
			}

			req304 := httptest.NewRequest(http.MethodGet, routes.DocsSpecsPath.String(), nil)
			req304.Header.Set("Accept", mediatypes.OpenAPIJSON.String())
			req304.Header.Set("Accept-Language", langTag.String())
			req304.Header.Set("If-None-Match", etag)
			rec304 := httptest.NewRecorder()
			handler.ServeHTTP(rec304, req304)
			if rec304.Code != http.StatusNotModified {
				t.Errorf("conditional GET %s status = %d, want %d", routes.DocsSpecsPath, rec304.Code, http.StatusNotModified)
			}

			var doc map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
				t.Fatalf("json.Unmarshal(spec): %v", err)
			}

			if doc["openapi"] != "3.1.0" {
				t.Errorf("openapi = %v, want 3.1.0", doc["openapi"])
			}
			info, _ := doc["info"].(map[string]any)
			for _, field := range []string{"title", "version", "description"} {
				if v, _ := info[field].(string); v == "" {
					t.Errorf("info.%s is empty", field)
				}
			}
			extDocs, _ := doc["externalDocs"].(map[string]any)
			if u, _ := extDocs["url"].(string); u == "" {
				t.Errorf("root externalDocs.url is empty")
			}

			var refs []string
			collectRefs(doc, &refs)
			if len(refs) == 0 {
				t.Fatalf("collectRefs found no $ref entries")
			}
			for _, ref := range refs {
				if !resolveJSONPointer(doc, ref) {
					t.Errorf("unresolved $ref %q", ref)
				}
			}

			components, _ := doc["components"].(map[string]any)
			compSchemas, _ := components["schemas"].(map[string]any)
			for _, wantKey := range []string{
				"TextsItem",
				"TextsItemMergePatch",
				"TextsItemStatus",
				"TextsItemFile",
				"ProblemsGeneric",
				"ProblemsErrors",
				"ProblemsExtensionsErrors",
				"LinksetJSON",
				"Linkset",
			} {
				if _, ok := compSchemas[wantKey]; !ok {
					t.Errorf("components.schemas missing %q (keys: %v)", wantKey, slices.Collect(maps.Keys(compSchemas)))
				}
			}
			for key, rawSchema := range compSchemas {
				m, _ := rawSchema.(map[string]any)
				if _, hasID := m["$id"]; hasID {
					t.Errorf("components.schemas[%q] unexpectedly contains $id", key)
				}
				if _, hasSchema := m["$schema"]; hasSchema {
					t.Errorf("components.schemas[%q] unexpectedly contains $schema", key)
				}
			}

			compParams, _ := components["parameters"].(map[string]any)
			for _, wantParam := range []string{string(routes.TextIDParam), "If-None-Match", "If-Match"} {
				if _, ok := compParams[wantParam]; !ok {
					t.Errorf("components.parameters missing %q", wantParam)
				}
			}
			compHeaders, _ := components["headers"].(map[string]any)
			for _, wantHeader := range []string{"ETag", "Link"} {
				hdr, ok := compHeaders[wantHeader].(map[string]any)
				if !ok {
					t.Errorf("components.headers missing %q", wantHeader)
					continue
				}
				if desc, _ := hdr["description"].(string); desc == "" {
					t.Errorf("components.headers[%q].description is empty", wantHeader)
				}
			}
			for _, wantHeader := range []string{"Location", "Content-Location", "Preference-Applied"} {
				if _, ok := compHeaders[wantHeader]; !ok {
					t.Errorf("components.headers missing %q", wantHeader)
				}
			}

			rawTags, _ := doc["tags"].([]any)
			if len(rawTags) == 0 {
				t.Fatalf("doc.tags is empty")
			}
			declaredTags := make(map[string]bool, len(rawTags))
			for i, rawTag := range rawTags {
				tagObj, _ := rawTag.(map[string]any)
				name, _ := tagObj["name"].(string)
				if name == "" {
					t.Errorf("tags[%d].name is empty", i)
					continue
				}
				if declaredTags[name] {
					t.Errorf("duplicate top-level tag %q", name)
				}
				declaredTags[name] = true
				if desc, _ := tagObj["description"].(string); desc == "" {
					t.Errorf("tags[%q].description is empty", name)
				}
				tagExt, _ := tagObj["externalDocs"].(map[string]any)
				if u, _ := tagExt["url"].(string); u == "" {
					t.Errorf("tags[%q].externalDocs.url is empty", name)
				}
			}

			rawPaths, _ := doc["paths"].(map[string]any)
			wantPatterns := mergedMeta.SortedPatterns()
			if len(rawPaths) != len(wantPatterns) {
				t.Fatalf("len(paths) = %d, want %d", len(rawPaths), len(wantPatterns))
			}

			opIDByPath := make(map[string]string, len(rawPaths))
			seenOpIDs := make(map[string]bool, len(rawPaths))
			validOpIDs := make(map[string]bool, len(rawPaths))

			for pathStr, rawPI := range rawPaths {
				pi, _ := rawPI.(map[string]any)
				if pi["get"] == nil {
					t.Fatalf("path %s missing get operation", pathStr)
				}
				for _, method := range []string{"get", "post", "patch", "put", "delete"} {
					op, _ := pi[method].(map[string]any)
					if op == nil {
						continue
					}
					upperMethod := strings.ToUpper(method)
					if summary, _ := op["summary"].(string); summary == "" {
						t.Errorf("%s %s summary is empty", upperMethod, pathStr)
					}
					opExt, _ := op["externalDocs"].(map[string]any)
					if u, _ := opExt["url"].(string); u == "" {
						t.Errorf("%s %s externalDocs.url is empty", upperMethod, pathStr)
					}
					opTags, _ := op["tags"].([]any)
					if len(opTags) == 0 {
						t.Errorf("%s %s has no tags", upperMethod, pathStr)
					}
					for _, rt := range opTags {
						tn, _ := rt.(string)
						if !declaredTags[tn] {
							t.Errorf("%s %s references undeclared tag %q", upperMethod, pathStr, tn)
						}
					}
					opID, _ := op["operationId"].(string)
					if opID == "" {
						t.Errorf("%s %s operationId is empty", upperMethod, pathStr)
					} else if seenOpIDs[opID] {
						t.Errorf("duplicate operationId %q on %s %s", opID, upperMethod, pathStr)
					}
					seenOpIDs[opID] = true
					validOpIDs[opID] = true
					opIDByPath[method+" "+pathStr] = opID

					opParams, _ := op["parameters"].([]any)
					for i, rp := range opParams {
						pm, _ := rp.(map[string]any)
						if _, isRef := pm["$ref"]; isRef {
							continue
						}
						if pm["in"] == "query" {
							if desc, _ := pm["description"].(string); desc == "" {
								t.Errorf("%s %s param[%d] (%v) has empty description", upperMethod, pathStr, i, pm["name"])
							}
						}
					}

					resps, _ := op["responses"].(map[string]any)
					if len(resps) == 0 {
						t.Errorf("%s %s has no responses", upperMethod, pathStr)
					}
					for status, rr := range resps {
						rm, _ := rr.(map[string]any)
						if desc, _ := rm["description"].(string); desc == "" {
							t.Errorf("%s %s response %s has empty description", upperMethod, pathStr, status)
						}
					}
				}
			}

			if firstLangOpIDs == nil {
				firstLangOpIDs = opIDByPath
			} else if !maps.Equal(firstLangOpIDs, opIDByPath) {
				t.Errorf("%s operationIds = %v, want %v", langTag, opIDByPath, firstLangOpIDs)
			}

			for pathStr, rawPI := range rawPaths {
				pi, _ := rawPI.(map[string]any)
				getOp, _ := pi["get"].(map[string]any)
				resps, _ := getOp["responses"].(map[string]any)
				for status, rr := range resps {
					rm, _ := rr.(map[string]any)
					links, _ := rm["links"].(map[string]any)
					for linkName, rl := range links {
						lm, _ := rl.(map[string]any)
						targetOpID, _ := lm["operationId"].(string)
						if !validOpIDs[targetOpID] {
							t.Errorf("GET %s response %s link %s references unknown operationId %q", pathStr, status, linkName, targetOpID)
						}
					}
				}
			}

			assertParamRef := func(pathStr, ref string, want bool) {
				t.Helper()
				pi, _ := rawPaths[pathStr].(map[string]any)
				getOp, _ := pi["get"].(map[string]any)
				params, _ := getOp["parameters"].([]any)
				found := false
				for _, rp := range params {
					pm, _ := rp.(map[string]any)
					if pm["$ref"] == ref {
						found = true
						break
					}
				}
				if found != want {
					t.Errorf("GET %s param $ref %q present = %v, want %v", pathStr, ref, found, want)
				}
			}

			for _, condPath := range []string{routes.RootPath.String(), texts.ItemPathPattern.String()} {
				assertParamRef(condPath, "#/components/parameters/If-None-Match", true)
				pi, _ := rawPaths[condPath].(map[string]any)
				getOp, _ := pi["get"].(map[string]any)
				resps, _ := getOp["responses"].(map[string]any)
				if _, has304 := resps["304"]; !has304 {
					t.Errorf("GET %s missing 304 response", condPath)
				}
				resp200, _ := resps["200"].(map[string]any)
				hdrs200, _ := resp200["headers"].(map[string]any)
				etagHdr, _ := hdrs200["ETag"].(map[string]any)
				if etagHdr["$ref"] != "#/components/headers/ETag" {
					t.Errorf("GET %s 200 ETag header = %#v, want $ref #/components/headers/ETag", condPath, etagHdr)
				}
			}

			statusPath := texts.StatusPathPattern.String()
			assertParamRef(statusPath, "#/components/parameters/If-None-Match", false)
			statusGet, _ := rawPaths[statusPath].(map[string]any)["get"].(map[string]any)
			statusResps, _ := statusGet["responses"].(map[string]any)
			if _, has304 := statusResps["304"]; has304 {
				t.Errorf("GET %s unexpectedly includes 304 response", statusPath)
			}
			if _, has204 := statusResps["204"]; !has204 {
				t.Errorf("GET %s missing 204 response", statusPath)
			}
			status200Hdrs, _ := statusResps["200"].(map[string]any)["headers"].(map[string]any)
			if _, hasETag := status200Hdrs["ETag"]; hasETag {
				t.Errorf("GET %s 200 unexpectedly includes ETag header", statusPath)
			}

			item200Links, _ := rawPaths[texts.ItemPathPattern.String()].(map[string]any)["get"].(map[string]any)["responses"].(map[string]any)["200"].(map[string]any)["links"].(map[string]any)
			searchLink, _ := item200Links["search"].(map[string]any)
			searchParams, _ := searchLink["parameters"].(map[string]any)
			if searchLink["operationId"] != "getSuggestions" || searchParams["source"] != "/texts/{$request.path.textID}" {
				t.Errorf("item 200 Search link = %#v", searchLink)
			}
			enclosureLink, _ := item200Links["enclosure"].(map[string]any)
			enclosureParams, _ := enclosureLink["parameters"].(map[string]any)
			if enclosureLink["operationId"] != "getTextsFile" || enclosureParams["textID"] != "$request.path.textID" {
				t.Errorf("item 200 Enclosure link = %#v", enclosureLink)
			}

			assertPostParam := func(op map[string]any, ref, inlineName string, want bool) {
				t.Helper()
				params, _ := op["parameters"].([]any)
				found := false
				for _, rp := range params {
					pm, _ := rp.(map[string]any)
					if ref != "" && pm["$ref"] == ref {
						found = true
						break
					}
					if inlineName != "" && pm["name"] == inlineName {
						found = true
						break
					}
				}
				if found != want {
					t.Errorf("POST %v param (ref=%q, name=%q) present = %v, want %v", op["operationId"], ref, inlineName, found, want)
				}
			}

			// POST /texts
			colPost, _ := rawPaths[texts.CollectionPath.String()].(map[string]any)["post"].(map[string]any)
			if colPost == nil {
				t.Fatalf("missing POST %s", texts.CollectionPath)
			}
			if colPost["operationId"] != "postTexts" {
				t.Errorf("POST /texts operationId = %v, want postTexts", colPost["operationId"])
			}
			assertPostParam(colPost, "", "Prefer", true)
			assertPostParam(colPost, "#/components/parameters/If-Match", "", false)
			colRB, _ := colPost["requestBody"].(map[string]any)
			if colRB["required"] != true {
				t.Errorf("POST /texts requestBody.required = %v, want true", colRB["required"])
			}
			colMP, _ := colRB["content"].(map[string]any)[mediatypes.MultipartForm.String()].(map[string]any)
			if colMP["schema"].(map[string]any)["$ref"] != "#/components/schemas/TextsCreate" {
				t.Errorf("POST /texts multipart schema = %#v", colMP["schema"])
			}
			if encFile, _ := colMP["encoding"].(map[string]any)["file"].(map[string]any); encFile["contentType"] != mediatypes.TextPlain.String() {
				t.Errorf("POST /texts multipart encoding.file = %#v", encFile)
			}
			colResps, _ := colPost["responses"].(map[string]any)
			resp201, ok := colResps["201"].(map[string]any)
			if !ok {
				t.Fatalf("POST /texts missing 201 response")
			}
			hdrs201, _ := resp201["headers"].(map[string]any)
			for _, h := range []string{"Location", "Content-Location", "ETag", "Link", "Preference-Applied"} {
				if _, ok := hdrs201[h]; !ok {
					t.Errorf("POST /texts 201 missing header %q", h)
				}
			}
			content201, _ := resp201["content"].(map[string]any)
			for _, mt := range []string{mediatypes.JSON.StringNoParams(), mediatypes.HTML.StringNoParams()} {
				if _, ok := content201[mt]; !ok {
					t.Errorf("POST /texts 201 missing content %q", mt)
				}
			}
			if r422, _ := colResps["422"].(map[string]any); r422["content"].(map[string]any)[mediatypes.ProblemJSON.String()].(map[string]any)["schema"].(map[string]any)["$ref"] != "#/components/schemas/ProblemsErrors" {
				t.Errorf("POST /texts 422 = %#v", r422)
			}
			for _, unexpected := range []string{"204", "412", "428"} {
				if _, ok := colResps[unexpected]; ok {
					t.Errorf("POST /texts unexpectedly has %s response", unexpected)
				}
			}

			// POST /texts/{textID}
			itemPost, _ := rawPaths[texts.ItemPathPattern.String()].(map[string]any)["post"].(map[string]any)
			if itemPost == nil {
				t.Fatalf("missing POST %s", texts.ItemPathPattern)
			}
			if itemPost["operationId"] != "postTextsItem" {
				t.Errorf("POST /texts/{textID} operationId = %v, want postTextsItem", itemPost["operationId"])
			}
			assertPostParam(itemPost, "#/components/parameters/If-Match", "", true)
			assertPostParam(itemPost, "", "Prefer", true)
			itemRB, _ := itemPost["requestBody"].(map[string]any)
			if itemRB["required"] != true {
				t.Errorf("POST /texts/{textID} requestBody.required = %v, want true", itemRB["required"])
			}
			itemMP, _ := itemRB["content"].(map[string]any)[mediatypes.MultipartForm.String()].(map[string]any)
			if itemMP["schema"].(map[string]any)["$ref"] != "#/components/schemas/TextsUpdate" {
				t.Errorf("POST /texts/{textID} multipart schema = %#v", itemMP["schema"])
			}
			if encFile, _ := itemMP["encoding"].(map[string]any)["file"].(map[string]any); encFile["contentType"] != mediatypes.TextPlain.String() {
				t.Errorf("POST /texts/{textID} multipart encoding.file = %#v", encFile)
			}
			itemResps, _ := itemPost["responses"].(map[string]any)
			for _, code := range []string{"200", "204", "412", "422", "428"} {
				if _, ok := itemResps[code]; !ok {
					t.Errorf("POST /texts/{textID} missing %s response", code)
				}
			}
			itemPost204Hdrs, _ := itemResps["204"].(map[string]any)["headers"].(map[string]any)
			for _, h := range []string{"Link", "Preference-Applied"} {
				if _, ok := itemPost204Hdrs[h]; !ok {
					t.Errorf("POST /texts/{textID} 204 missing %s header", h)
				}
			}
			if _, hasETag := itemPost204Hdrs["ETag"]; hasETag {
				t.Errorf("POST /texts/{textID} 204 unexpectedly includes ETag header")
			}

			// POST /texts/{textID}/delete
			delPost, _ := rawPaths[texts.DeleteFormPathPattern.String()].(map[string]any)["post"].(map[string]any)
			if delPost == nil {
				t.Fatalf("missing POST %s", texts.DeleteFormPathPattern)
			}
			if delPost["operationId"] != "postTextsDeleteForm" {
				t.Errorf("POST /texts/{textID}/delete operationId = %v, want postTextsDeleteForm", delPost["operationId"])
			}
			assertPostParam(delPost, "#/components/parameters/If-Match", "", true)
			delRB, _ := delPost["requestBody"].(map[string]any)
			if req, _ := delRB["required"].(bool); req {
				t.Errorf("POST /texts/{textID}/delete requestBody.required = true, want false/omitted")
			}
			delURL, _ := delRB["content"].(map[string]any)[mediatypes.URLEncoded.String()].(map[string]any)
			if delURL["schema"].(map[string]any)["type"] != "object" {
				t.Errorf("POST /texts/{textID}/delete url-encoded schema = %#v", delURL["schema"])
			}
			delResps, _ := delPost["responses"].(map[string]any)
			del204, ok := delResps["204"].(map[string]any)
			if !ok {
				t.Fatalf("POST /texts/{textID}/delete missing 204 response")
			}
			if _, hasContent := del204["content"]; hasContent {
				t.Errorf("POST /texts/{textID}/delete 204 unexpectedly has content")
			}
			if _, hasLink := del204["headers"].(map[string]any)["Link"]; !hasLink {
				t.Errorf("POST /texts/{textID}/delete 204 missing Link header")
			}
			for _, code := range []string{"412", "428"} {
				if _, ok := delResps[code]; !ok {
					t.Errorf("POST /texts/{textID}/delete missing %s response", code)
				}
			}
			if _, ok := delResps["422"]; ok {
				t.Errorf("POST /texts/{textID}/delete unexpectedly has 422 response")
			}

			// DELETE /texts/{textID}
			itemDelete, _ := rawPaths[texts.ItemPathPattern.String()].(map[string]any)["delete"].(map[string]any)
			if itemDelete == nil {
				t.Fatalf("missing DELETE %s", texts.ItemPathPattern)
			}
			if itemDelete["operationId"] != "deleteTextsItem" {
				t.Errorf("DELETE /texts/{textID} operationId = %v, want deleteTextsItem", itemDelete["operationId"])
			}
			assertPostParam(itemDelete, "#/components/parameters/If-Match", "", true)
			if _, hasRB := itemDelete["requestBody"]; hasRB {
				t.Errorf("DELETE /texts/{textID} unexpectedly has requestBody")
			}
			itemDelResps, _ := itemDelete["responses"].(map[string]any)
			itemDel204, ok := itemDelResps["204"].(map[string]any)
			if !ok {
				t.Fatalf("DELETE /texts/{textID} missing 204 response")
			}
			if _, hasContent := itemDel204["content"]; hasContent {
				t.Errorf("DELETE /texts/{textID} 204 unexpectedly has content")
			}
			itemDelHdrs, _ := itemDel204["headers"].(map[string]any)
			if _, hasLink := itemDelHdrs["Link"]; !hasLink {
				t.Errorf("DELETE /texts/{textID} 204 missing Link header")
			}
			if _, hasETag := itemDelHdrs["ETag"]; hasETag {
				t.Errorf("DELETE /texts/{textID} 204 unexpectedly has ETag header")
			}
			for _, code := range []string{"404", "412", "428", "4XX", "500"} {
				if _, ok := itemDelResps[code]; !ok {
					t.Errorf("DELETE /texts/{textID} missing %s response", code)
				}
			}
			if _, ok := itemDelResps["422"]; ok {
				t.Errorf("DELETE /texts/{textID} unexpectedly has 422 response")
			}

			// PUT /texts/{textID}/file
			filePut, _ := rawPaths[texts.FilePathPattern.String()].(map[string]any)["put"].(map[string]any)
			if filePut == nil {
				t.Fatalf("missing PUT %s", texts.FilePathPattern)
			}
			if filePut["operationId"] != "putTextsFile" {
				t.Errorf("PUT /texts/{textID}/file operationId = %v, want putTextsFile", filePut["operationId"])
			}
			assertPostParam(filePut, "#/components/parameters/If-Match", "", true)
			filePutRB, _ := filePut["requestBody"].(map[string]any)
			if filePutRB["required"] != true {
				t.Errorf("PUT /texts/{textID}/file requestBody.required = %v, want true", filePutRB["required"])
			}
			filePutContent, _ := filePutRB["content"].(map[string]any)
			filePutText, _ := filePutContent[mediatypes.TextPlain.StringNoParams()].(map[string]any)
			if filePutText["schema"].(map[string]any)["$ref"] != "#/components/schemas/TextsItemFile" {
				t.Errorf("PUT /texts/{textID}/file text/plain schema = %#v", filePutText["schema"])
			}
			filePutResps, _ := filePut["responses"].(map[string]any)
			filePut204, ok := filePutResps["204"].(map[string]any)
			if !ok {
				t.Fatalf("PUT /texts/{textID}/file missing 204 response")
			}
			if _, hasContent := filePut204["content"]; hasContent {
				t.Errorf("PUT /texts/{textID}/file 204 unexpectedly has content")
			}
			filePutHdrs, _ := filePut204["headers"].(map[string]any)
			for _, h := range []string{"Link", "ETag"} {
				if _, ok := filePutHdrs[h]; !ok {
					t.Errorf("PUT /texts/{textID}/file 204 missing %s header", h)
				}
			}
			if r422, _ := filePutResps["422"].(map[string]any); r422["content"].(map[string]any)[mediatypes.ProblemJSON.String()].(map[string]any)["schema"].(map[string]any)["$ref"] != "#/components/schemas/ProblemsErrors" {
				t.Errorf("PUT /texts/{textID}/file 422 = %#v", r422)
			}
			for _, code := range []string{"404", "412", "428", "4XX", "500"} {
				if _, ok := filePutResps[code]; !ok {
					t.Errorf("PUT /texts/{textID}/file missing %s response", code)
				}
			}

			// PATCH /texts/{textID}
			itemPatch, _ := rawPaths[texts.ItemPathPattern.String()].(map[string]any)["patch"].(map[string]any)
			if itemPatch == nil {
				t.Fatalf("missing PATCH %s", texts.ItemPathPattern)
			}
			if itemPatch["operationId"] != "patchTextsItem" {
				t.Errorf("PATCH /texts/{textID} operationId = %v, want patchTextsItem", itemPatch["operationId"])
			}
			assertPostParam(itemPatch, "#/components/parameters/If-Match", "", true)
			assertPostParam(itemPatch, "", "Prefer", true)
			var patchPreferEnum []any
			for _, rp := range itemPatch["parameters"].([]any) {
				pm, _ := rp.(map[string]any)
				if pm["name"] == "Prefer" {
					ps, _ := pm["schema"].(map[string]any)
					if ps["type"] != "array" {
						t.Errorf("PATCH /texts/{textID} Prefer schema.type = %v, want array", ps["type"])
					}
					items, _ := ps["items"].(map[string]any)
					if items["type"] != "string" {
						t.Errorf("PATCH /texts/{textID} Prefer items.type = %v, want string", items["type"])
					}
					patchPreferEnum, _ = items["enum"].([]any)
				}
			}
			wantPreferEnum := []string{
				string(meta.ReturnMinimal),
				string(meta.ReturnRepresentation),
				string(meta.HandlingLenient),
				string(meta.HandlingStrict),
			}
			if len(patchPreferEnum) != len(wantPreferEnum) {
				t.Errorf("PATCH /texts/{textID} Prefer enum = %v, want %v", patchPreferEnum, wantPreferEnum)
			} else {
				for i, want := range wantPreferEnum {
					if patchPreferEnum[i] != want {
						t.Errorf("PATCH /texts/{textID} Prefer enum[%d] = %v, want %q", i, patchPreferEnum[i], want)
					}
				}
			}
			itemPatchRB, _ := itemPatch["requestBody"].(map[string]any)
			if itemPatchRB["required"] != true {
				t.Errorf("PATCH /texts/{textID} requestBody.required = %v, want true", itemPatchRB["required"])
			}
			itemPatchMP, _ := itemPatchRB["content"].(map[string]any)[mediatypes.MergePatchJSON.String()].(map[string]any)
			if itemPatchMP["schema"].(map[string]any)["$ref"] != "#/components/schemas/TextsItemMergePatch" {
				t.Errorf("PATCH /texts/{textID} merge-patch schema = %#v", itemPatchMP["schema"])
			}
			itemPatchResps, _ := itemPatch["responses"].(map[string]any)
			patch200, ok := itemPatchResps["200"].(map[string]any)
			if !ok {
				t.Fatalf("PATCH /texts/{textID} missing 200 response")
			}
			patch200Hdrs, _ := patch200["headers"].(map[string]any)
			for _, h := range []string{"Link", "ETag", "Preference-Applied"} {
				if _, ok := patch200Hdrs[h]; !ok {
					t.Errorf("PATCH /texts/{textID} 200 missing %s header", h)
				}
			}
			patch200Content, _ := patch200["content"].(map[string]any)
			for _, mt := range []string{mediatypes.JSON.StringNoParams(), mediatypes.HTML.StringNoParams()} {
				if _, ok := patch200Content[mt]; !ok {
					t.Errorf("PATCH /texts/{textID} 200 missing %s content", mt)
				}
			}
			patch204, ok := itemPatchResps["204"].(map[string]any)
			if !ok {
				t.Fatalf("PATCH /texts/{textID} missing 204 response")
			}
			if _, hasContent := patch204["content"]; hasContent {
				t.Errorf("PATCH /texts/{textID} 204 unexpectedly has content")
			}
			patch204Hdrs, _ := patch204["headers"].(map[string]any)
			for _, h := range []string{"Link", "Preference-Applied"} {
				if _, ok := patch204Hdrs[h]; !ok {
					t.Errorf("PATCH /texts/{textID} 204 missing %s header", h)
				}
			}
			if _, hasETag := patch204Hdrs["ETag"]; hasETag {
				t.Errorf("PATCH /texts/{textID} 204 unexpectedly includes ETag header")
			}
			if r422, _ := itemPatchResps["422"].(map[string]any); r422["content"].(map[string]any)[mediatypes.ProblemJSON.String()].(map[string]any)["schema"].(map[string]any)["$ref"] != "#/components/schemas/ProblemsErrors" {
				t.Errorf("PATCH /texts/{textID} 422 = %#v", r422)
			}
			for _, code := range []string{"404", "412", "428", "4XX", "500"} {
				if _, ok := itemPatchResps[code]; !ok {
					t.Errorf("PATCH /texts/{textID} missing %s response", code)
				}
			}

			suggResps, _ := rawPaths[routes.SuggestionsPath.String()].(map[string]any)["get"].(map[string]any)["responses"].(map[string]any)
			for _, code := range []string{"409", "422"} {
				rm, ok := suggResps[code].(map[string]any)
				if !ok {
					t.Errorf("GET /suggestions missing %s response", code)
					continue
				}
				schemaObj, _ := rm["content"].(map[string]any)[mediatypes.ProblemJSON.String()].(map[string]any)["schema"].(map[string]any)
				if schemaObj["$ref"] != "#/components/schemas/ProblemsErrors" {
					t.Errorf("GET /suggestions %s schema = %#v, want #/components/schemas/ProblemsErrors", code, schemaObj)
				}
			}

			rootContent, _ := rawPaths[routes.RootPath.String()].(map[string]any)["get"].(map[string]any)["responses"].(map[string]any)["200"].(map[string]any)["content"].(map[string]any)
			if ref := rootContent[mediatypes.LinksetJSON.String()].(map[string]any)["schema"].(map[string]any)["$ref"]; ref != "#/components/schemas/LinksetJSON" {
				t.Errorf("root linkset+json schema $ref = %v, want #/components/schemas/LinksetJSON", ref)
			}
			if ref := rootContent[mediatypes.Linkset.String()].(map[string]any)["schema"].(map[string]any)["$ref"]; ref != "#/components/schemas/Linkset" {
				t.Errorf("root linkset schema $ref = %v, want #/components/schemas/Linkset", ref)
			}

			linksetJSONSchema, _ := compSchemas["LinksetJSON"].(map[string]any)
			if linksetJSONSchema["type"] != "object" {
				t.Errorf("components.schemas.LinksetJSON type = %v, want object", linksetJSONSchema["type"])
			}
			if _, hasAddProps := linksetJSONSchema["additionalProperties"]; hasAddProps {
				t.Errorf("components.schemas.LinksetJSON unexpectedly sets additionalProperties")
			}
			if desc, _ := linksetJSONSchema["description"].(string); !strings.Contains(desc, "https://www.rfc-editor.org/rfc/rfc9264.txt") {
				t.Errorf("components.schemas.LinksetJSON description = %q, want RFC 9264 URL", desc)
			}
			if ext, _ := linksetJSONSchema["externalDocs"].(map[string]any); ext["url"] != "https://www.rfc-editor.org/rfc/rfc9264.txt" {
				t.Errorf("components.schemas.LinksetJSON externalDocs = %#v", ext)
			}

			linksetTxtSchema, _ := compSchemas["Linkset"].(map[string]any)
			if linksetTxtSchema["type"] != "string" {
				t.Errorf("components.schemas.Linkset type = %v, want string", linksetTxtSchema["type"])
			}
			if desc, _ := linksetTxtSchema["description"].(string); !strings.Contains(desc, "https://www.rfc-editor.org/rfc/rfc9264.txt") {
				t.Errorf("components.schemas.Linkset description = %q, want RFC 9264 URL", desc)
			}
			if ext, _ := linksetTxtSchema["externalDocs"].(map[string]any); ext["url"] != "https://www.rfc-editor.org/rfc/rfc9264.txt" {
				t.Errorf("components.schemas.Linkset externalDocs = %#v", ext)
			}
		})
	}
}

func resolveJSONPointer(doc map[string]any, ptr string) bool {
	if !strings.HasPrefix(ptr, "#/") {
		return false
	}
	var cur any = doc
	for seg := range strings.SplitSeq(ptr[2:], "/") {
		seg = strings.ReplaceAll(strings.ReplaceAll(seg, "~1", "/"), "~0", "~")
		m, ok := cur.(map[string]any)
		if !ok {
			return false
		}
		cur, ok = m[seg]
		if !ok {
			return false
		}
	}
	return cur != nil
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
