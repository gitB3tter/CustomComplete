package docs

import (
	"customcomplete/internal/cache"
	"customcomplete/internal/i18n"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"customcomplete/internal/transport"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/prefer"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

const (
	openAPIVersion = "3.1.0"
	rfc9264URL     = "https://www.rfc-editor.org/rfc/rfc9264.txt"
)

type openAPIPaths map[routepath.Pattern]openAPIPathItem

func (p openAPIPaths) MarshalJSON() ([]byte, error) {
	out := make(map[string]openAPIPathItem, len(p))
	for k, v := range p {
		out[k.String()] = v
	}
	return json.Marshal(out)
}

type openAPI struct {
	OpenAPI      string               `json:"openapi"`
	Info         openAPIInfo          `json:"info"`
	ExternalDocs *openAPIExternalDocs `json:"externalDocs,omitempty"`
	Tags         []openAPITag         `json:"tags,omitempty"`
	Paths        openAPIPaths         `json:"paths"`
	Components   *openAPIComponents   `json:"components,omitempty"`
}

type openAPITag struct {
	Name         string               `json:"name"`
	Description  string               `json:"description,omitempty"`
	ExternalDocs *openAPIExternalDocs `json:"externalDocs,omitempty"`
}

type openAPIInfo struct {
	Title       string `json:"title"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
}

type openAPIExternalDocs struct {
	Description string `json:"description,omitempty"`
	URL         string `json:"url"`
}

type openAPISchema struct {
	schema.Schema
	ExternalDocs *openAPIExternalDocs `json:"externalDocs,omitempty"`
}

func newComponents() openAPIComponents {
	return openAPIComponents{
		Schemas:    make(map[string]openAPISchema),
		Parameters: make(map[string]openAPIParam),
		Headers:    make(map[string]openAPIHeader),
	}
}

type openAPIComponents struct {
	Schemas    map[string]openAPISchema `json:"schemas,omitempty"`
	Parameters map[string]openAPIParam  `json:"parameters,omitempty"`
	Headers    map[string]openAPIHeader `json:"headers,omitempty"`
}

func (c *openAPIComponents) schemaRef(key string, s openAPISchema) schema.Schema {
	if _, exists := c.Schemas[key]; !exists {
		c.Schemas[key] = s
	}
	return schema.RefPtr("#/components/schemas/" + key)
}

func (c *openAPIComponents) paramRef(key string, param openAPIParam) openAPIParam {
	if _, exists := c.Parameters[key]; !exists {
		c.Parameters[key] = param
	}
	return openAPIParam{Ref: "#/components/parameters/" + key}
}

func (c *openAPIComponents) headerRef(key string, header openAPIHeader) openAPIHeader {
	if _, exists := c.Headers[key]; !exists {
		c.Headers[key] = header
	}
	return openAPIHeader{Ref: "#/components/headers/" + key}
}

type openAPIPathItem struct {
	Summary     string            `json:"summary,omitempty"`
	Description string            `json:"description,omitempty"`
	Parameters  []openAPIParam    `json:"parameters,omitempty"`
	Get         *openAPIOperation `json:"get,omitempty"`
	Post        *openAPIOperation `json:"post,omitempty"`
	Patch       *openAPIOperation `json:"patch,omitempty"`
	Put         *openAPIOperation `json:"put,omitempty"`
	Delete      *openAPIOperation `json:"delete,omitempty"`
}

type openAPIParam struct {
	Ref         string        `json:"$ref,omitempty"`
	Name        string        `json:"name,omitempty"`
	In          string        `json:"in,omitempty"`
	Description string        `json:"description,omitempty"`
	Required    bool          `json:"required,omitempty"`
	Schema      schema.Schema `json:"schema,omitzero"`
}

type openAPIOperation struct {
	Tags         []string                   `json:"tags,omitempty"`
	Summary      string                     `json:"summary,omitempty"`
	Description  string                     `json:"description,omitempty"`
	ExternalDocs *openAPIExternalDocs       `json:"externalDocs,omitempty"`
	OperationID  string                     `json:"operationId,omitempty"`
	Parameters   []openAPIParam             `json:"parameters,omitempty"`
	RequestBody  *openAPIRequestBody        `json:"requestBody,omitempty"`
	Responses    map[string]openAPIResponse `json:"responses"`
}

type openAPIRequestBody struct {
	Required bool                        `json:"required,omitempty"`
	Content  map[string]openAPIMediaType `json:"content"`
}

type openAPIResponse struct {
	Description string                      `json:"description"`
	Headers     map[string]openAPIHeader    `json:"headers,omitempty"`
	Content     map[string]openAPIMediaType `json:"content,omitempty"`
	Links       map[string]openAPILink      `json:"links,omitempty"`
}

type openAPILink struct {
	OperationID string            `json:"operationId"`
	Parameters  map[string]string `json:"parameters,omitempty"`
	Description string            `json:"description,omitempty"`
}

type openAPIHeader struct {
	Ref         string        `json:"$ref,omitempty"`
	Description string        `json:"description,omitempty"`
	Schema      schema.Schema `json:"schema,omitzero"`
}

type openAPIMediaType struct {
	Schema   schema.Schema              `json:"schema"`
	Encoding map[string]openAPIEncoding `json:"encoding,omitempty"`
}

type openAPIEncoding struct {
	ContentType string `json:"contentType,omitempty"`
}

func (h *docsHandler) initSpecs(schemas map[routepath.Path]schema.RootFunc) error {
	content := make(map[language.Tag][]byte, len(i18n.SupportedLanguages))
	escapes := make(map[language.Tag]weblinking.Link, len(i18n.SupportedLanguages))
	links := make(map[language.Tag]weblinking.Links, len(i18n.SupportedLanguages))

	specsPath := h.meta.SpecsPath()
	if specsPath.IsZero() {
		specsPath = routes.DocsSpecsPath
	}

	for _, langTag := range i18n.SupportedLanguages {
		T := i18n.Func(langTag)
		spec, err := buildSpec(h.meta, schemas, langTag)
		if err != nil {
			return err
		}
		b, err := json.Marshal(spec)
		if err != nil {
			return err
		}
		content[langTag] = b

		upLink := weblinking.New(weblinking.Up, routes.DocsPath.URL()).
			WithTitle(T(i18n.NavigationDocumentation))
		escapes[langTag] = upLink
		links[langTag] = weblinking.Links{
			weblinking.New(weblinking.Self, specsPath.URL()).
				WithTitle(T(i18n.NavigationDocsSpecs)).
				WithType(mediatype.OpenAPIJSON),
			upLink,
		}
	}

	h.cache[specsPath] = transport.NewCachePath(specsPath, escapes, links).
		With(mediatype.OpenAPIJSON, content)
	return nil
}

func buildSpec(m meta.Meta, schemas map[routepath.Path]schema.RootFunc, langTag language.Tag) (doc openAPI, err error) {
	components := newComponents()
	if components.Schemas, err = componentSchemas(schemas, langTag); err != nil {
		return
	}
	paths, tags, err := buildPaths(m, &components, langTag)
	if err != nil {
		return
	}
	doc = openAPI{
		OpenAPI: openAPIVersion,
		Info: openAPIInfo{
			Title:       i18n.Translate(langTag, i18n.ApplicationName),
			Version:     routes.ApiVersion,
			Description: i18n.Translate(langTag, i18n.HomeSubtitle),
		},
		ExternalDocs: &openAPIExternalDocs{
			Description: i18n.Translate(langTag, i18n.DocsServiceDocDescription),
			URL:         routes.DocsPath.String(),
		},
		Tags:       tags,
		Paths:      paths,
		Components: &components,
	}

	return doc, nil
}

func componentSchemaRef(p routepath.Path) string {
	return "#/components/schemas/" + schemaKey(p)
}

func componentSchemas(schemas map[routepath.Path]schema.RootFunc, langTag language.Tag) (map[string]openAPISchema, error) {
	out := make(map[string]openAPISchema, len(schemas))

	for id, rootFunc := range schemas {
		root := rootFunc(langTag)
		path := id
		key := schemaKey(path)
		if _, dup := out[key]; dup {
			return nil, fmt.Errorf("docs: duplicate OpenAPI component schema key %q (from %s)", key, path)
		}
		out[key] = openAPISchema{Schema: root.Schema.RewriteRefs(componentSchemaRef)}
	}
	return out, nil
}

func buildPaths(m meta.Meta, components *openAPIComponents, langTag language.Tag) (map[routepath.Pattern]openAPIPathItem, []openAPITag, error) {
	patterns := m.SortedPatterns()
	paths := make(map[routepath.Pattern]openAPIPathItem, len(patterns))
	var tags []openAPITag
	seenTags := make(map[string]struct{})
	seenOpIDs := make(map[string]routepath.Path)
	registerOpID := func(method string, docPath routepath.Path) (string, error) {
		id := operationID(method, docPath)
		if prev, exists := seenOpIDs[id]; exists {
			return "", fmt.Errorf("docs: duplicate OpenAPI operationId %q (from %s and %s)", id, prev, docPath)
		}
		seenOpIDs[id] = docPath
		return id, nil
	}

	for _, pattern := range patterns {

		metaResource := m.MustResource(pattern)

		tagRes := tagResource(m, metaResource, len(patterns))
		tagName := tagRes.Title(langTag)
		if _, exists := seenTags[tagName]; !exists {
			seenTags[tagName] = struct{}{}
			tag := openAPITag{
				Name:         tagName,
				Description:  tagRes.Description(langTag),
				ExternalDocs: &openAPIExternalDocs{URL: tagRes.DocPath.String()},
			}
			tags = append(tags, tag)
		}

		params := pathParams(pattern, metaResource.PathParams(), components)

		path := openAPIPathItem{
			Summary:     metaResource.Title(langTag),
			Description: metaResource.Description(langTag),
			Parameters:  params,
		}

		resps := genericResponses(metaResource, langTag)
		maps.Copy(resps, getResponses(metaResource.Get(), components, langTag))
		if links := getLinks(m, metaResource, langTag); len(links) > 0 {
			okResp := resps[strconv.Itoa(http.StatusOK)]
			okResp.Links = links
			resps[strconv.Itoa(http.StatusOK)] = okResp
		}
		getOpID, err := registerOpID(http.MethodGet, metaResource.DocPath)
		if err != nil {
			return nil, nil, err
		}
		path.Get = &openAPIOperation{
			Tags:    []string{tagName},
			Summary: metaResource.Title(langTag),
			ExternalDocs: &openAPIExternalDocs{
				URL: metaResource.DocPath.String(),
			},
			OperationID: getOpID,
			Parameters:  getParams(metaResource.Get(), components, langTag),
			Responses:   resps,
		}

		if metaResource.Post != nil {
			postOpID, err := registerOpID(http.MethodPost, metaResource.DocPath)
			if err != nil {
				return nil, nil, err
			}
			postResps := genericResponses(metaResource, langTag)
			maps.Copy(postResps, postResponses(m, metaResource, components, langTag))
			path.Post = &openAPIOperation{
				Tags:    []string{tagName},
				Summary: metaResource.Title(langTag),
				ExternalDocs: &openAPIExternalDocs{
					URL: metaResource.DocPath.String(),
				},
				OperationID: postOpID,
				Parameters:  postParams(metaResource.Post, components),
				RequestBody: postRequestBody(metaResource.Post, langTag),
				Responses:   postResps,
			}
		}

		if metaResource.Patch != nil {
			patchOpID, err := registerOpID(http.MethodPatch, metaResource.DocPath)
			if err != nil {
				return nil, nil, err
			}
			patchResps := genericResponses(metaResource, langTag)
			maps.Copy(patchResps, patchResponses(metaResource, components, langTag))
			path.Patch = &openAPIOperation{
				Tags:    []string{tagName},
				Summary: metaResource.Title(langTag),
				ExternalDocs: &openAPIExternalDocs{
					URL: metaResource.DocPath.String(),
				},
				OperationID: patchOpID,
				Parameters:  patchParams(metaResource.Patch, components),
				RequestBody: patchRequestBody(metaResource, langTag),
				Responses:   patchResps,
			}
		}

		if metaResource.Put != nil {
			putOpID, err := registerOpID(http.MethodPut, metaResource.DocPath)
			if err != nil {
				return nil, nil, err
			}
			putResps := genericResponses(metaResource, langTag)
			maps.Copy(putResps, putResponses(metaResource, components, langTag))
			path.Put = &openAPIOperation{
				Tags:    []string{tagName},
				Summary: metaResource.Title(langTag),
				ExternalDocs: &openAPIExternalDocs{
					URL: metaResource.DocPath.String(),
				},
				OperationID: putOpID,
				Parameters:  putParams(metaResource.Put, components),
				RequestBody: putRequestBody(metaResource.Get(), langTag),
				Responses:   putResps,
			}
		}

		if metaResource.Delete != nil {
			delOpID, err := registerOpID(http.MethodDelete, metaResource.DocPath)
			if err != nil {
				return nil, nil, err
			}
			delResps := genericResponses(metaResource, langTag)
			maps.Copy(delResps, deleteResponses(metaResource.Delete, components, langTag))
			path.Delete = &openAPIOperation{
				Tags:    []string{tagName},
				Summary: metaResource.Title(langTag),
				ExternalDocs: &openAPIExternalDocs{
					URL: metaResource.DocPath.String(),
				},
				OperationID: delOpID,
				Parameters:  deleteParams(metaResource.Delete, components),
				Responses:   delResps,
			}
		}

		paths[pattern] = path
	}
	return paths, tags, nil
}

func tagResource(m meta.Meta, res *meta.Resource, maxDepth int) *meta.Resource {
	cur := res
	for range maxDepth {
		parent, _, ok := m.Parent(cur)
		if !ok || parent.Pattern() == m.RootPath() {
			return cur
		}
		cur = parent
	}
	return cur
}

func operationID(method string, docPath routepath.Path) string {
	s := docPath.String()
	s = strings.TrimPrefix(s, routes.DocsPath.String()+"/")
	s = strings.TrimPrefix(s, "/")
	return strings.ToLower(method) + toPascalCase(s)
}

func pathParams(pattern routepath.Pattern, params map[routepath.Param]schema.Schema, components *openAPIComponents) []openAPIParam {
	names := pattern.Params()
	if len(names) == 0 {
		return nil
	}
	out := make([]openAPIParam, 0, len(names))
	for _, name := range names {
		s := params[name]
		param := components.paramRef(name.String(), openAPIParam{
			Name:     name.String(),
			In:       "path",
			Required: true,
			Schema:   s,
		})
		out = append(out, param)
	}
	return out
}

func queryParams(params []meta.QueryParam, langTag language.Tag) []openAPIParam {
	if len(params) == 0 {
		return nil
	}
	out := make([]openAPIParam, 0, len(params))
	for _, qp := range params {
		out = append(out, openAPIParam{
			Name:        qp.Name,
			In:          "query",
			Description: qp.Description(langTag),
			Required:    qp.Required,
			Schema:      qp.Schema,
		})
	}
	return out
}

func supportsConditionalGet(get meta.Get) bool {
	for _, resp := range get.Responses {
		if resp.Type == mediatype.TextEventStream {
			continue
		}
		if get.CacheControlFor(resp.Type) != cache.NoStore {
			return true
		}
	}
	return false
}

func supportsEventStream(get meta.Get) bool {
	return slices.Contains(get.ResponseTypes(), mediatype.TextEventStream)
}

func hasValidatableQueryParams(params []meta.QueryParam) bool {
	for _, qp := range params {
		if qp.Required || !qp.Schema.IsUnconstrainedString() {
			return true
		}
	}
	return false
}

func strongETagTypes(responses meta.Responses) mediatype.Types {
	var out mediatype.Types
	for _, resp := range responses {
		if resp.EtagStrong {
			out = append(out, resp.Type)
		}
	}
	return out
}

func getParams(get meta.Get, components *openAPIComponents, langTag language.Tag) []openAPIParam {
	params := queryParams(get.QueryParams, langTag)
	if supportsConditionalGet(get) {
		params = append(params, components.paramRef("If-None-Match", openAPIParam{
			Name:   "If-None-Match",
			In:     "header",
			Schema: schema.New(schema.String),
		}))
	}
	return params
}

func ifMatchParam(components *openAPIComponents) openAPIParam {
	return components.paramRef("If-Match", openAPIParam{
		Name:     "If-Match",
		In:       "header",
		Required: true,
		Schema:   schema.New(schema.String),
	})
}

func preferParam(prefs prefer.Preferences) openAPIParam {
	enum := make([]any, 0, len(prefs))
	for _, pref := range prefs {
		enum = append(enum, string(pref))
	}
	return openAPIParam{
		Name:   "Prefer",
		In:     "header",
		Schema: schema.New(schema.Array).WithItems(schema.New(schema.String).WithEnum(enum...)),
	}
}

func postParams(post *meta.Post, components *openAPIComponents) []openAPIParam {
	var params []openAPIParam
	if post.PreconditionRequired {
		params = append(params, ifMatchParam(components))
	}
	if len(post.Preferences) > 0 {
		params = append(params, preferParam(post.Preferences))
	}
	return params
}

func deleteParams(del *meta.Delete, components *openAPIComponents) []openAPIParam {
	if del.PreconditionRequired {
		return []openAPIParam{ifMatchParam(components)}
	}
	return nil
}

func putParams(put *meta.Put, components *openAPIComponents) []openAPIParam {
	if put.PreconditionRequired {
		return []openAPIParam{ifMatchParam(components)}
	}
	return nil
}

func patchParams(patch *meta.Patch, components *openAPIComponents) []openAPIParam {
	var params []openAPIParam
	if patch.PreconditionRequired {
		params = append(params, ifMatchParam(components))
	}
	if len(patch.Preferences) > 0 {
		params = append(params, preferParam(patch.Preferences))
	}
	return params
}

func patchRequestBody(res *meta.Resource, langTag language.Tag) *openAPIRequestBody {
	cts := res.Patch.ContentTypes.Sorted()
	content := make(map[string]openAPIMediaType, len(cts))
	for _, ct := range cts {
		if fn := res.PatchSchema(ct); fn != nil {
			content[ct.Essence()] = openAPIMediaType{Schema: schemaRef(fn(langTag).ID)}
		} else {
			content[ct.Essence()] = openAPIMediaType{Schema: schema.Schema{Type: schema.Object}}
		}
	}
	return &openAPIRequestBody{
		Required: true,
		Content:  content,
	}
}

func putRequestBody(get meta.Get, langTag language.Tag) *openAPIRequestBody {
	resp := get.Responses[0]
	return &openAPIRequestBody{
		Required: true,
		Content: map[string]openAPIMediaType{
			resp.Type.Essence(): {
				Schema: schemaRef(resp.Schema(langTag).ID),
			},
		},
	}
}

func postRequestBody(post *meta.Post, langTag language.Tag) *openAPIRequestBody {
	content := make(map[string]openAPIMediaType, len(post.Requests))
	for _, ct := range post.ContentTypes() {
		if fn := post.Requests[ct]; fn != nil {
			root := fn(langTag)
			mt := openAPIMediaType{Schema: schemaRef(root.ID)}
			if ct == mediatype.MultipartForm {
				mt.Encoding = multipartEncoding(root)
			}
			content[ct.Essence()] = mt
		} else {
			content[ct.Essence()] = openAPIMediaType{Schema: schema.Schema{Type: schema.Object}}
		}
	}
	return &openAPIRequestBody{
		Required: postHasRequestSchema(post),
		Content:  content,
	}
}

func linkHeader(components *openAPIComponents, langTag language.Tag) openAPIHeader {
	return components.headerRef("Link", openAPIHeader{
		Description: i18n.Translate(langTag, i18n.HTTPLink),
		Schema:      schema.New(schema.String),
	})
}

func preferenceAppliedHeader(components *openAPIComponents) openAPIHeader {
	return components.headerRef("Preference-Applied", openAPIHeader{
		Schema: schema.New(schema.String),
	})
}

func getHeaders(get meta.Get, components *openAPIComponents, langTag language.Tag) map[string]openAPIHeader {
	T := i18n.Func(langTag)
	headers := map[string]openAPIHeader{
		"Link": linkHeader(components, langTag),
	}

	if supportsConditionalGet(get) {
		etag := components.headerRef("ETag", openAPIHeader{
			Description: T(i18n.HTTPETag),
			Schema:      schema.New(schema.String),
		})
		strongTypes := strongETagTypes(get.Responses)
		switch len(strongTypes) {
		case 0:
			// use base component description as-is
		case len(get.Responses):
			etag.Description = T(i18n.HTTPETagStrong)
		default:
			etag.Description = T(i18n.HTTPETagStrongFor, strongTypes.String())
		}
		headers["ETag"] = etag
	}

	return headers
}

func getLinks(m meta.Meta, res *meta.Resource, langTag language.Tag) map[string]openAPILink {
	resLinks := res.Links()
	if len(resLinks) == 0 {
		return nil
	}
	resParams := res.Pattern().Params()
	links := make(map[string]openAPILink, len(resLinks))
	for _, link := range resLinks {
		if link.IsExternal() {
			continue
		}
		target := m.MustResource(link.Pattern())
		key := linkKey(link.Rel())
		if _, exists := links[key]; exists {
			docSuffix := strings.TrimPrefix(target.DocPath.String(), routes.DocsPath.String()+"/")
			docSuffix = strings.TrimPrefix(docSuffix, "/")
			key += "-" + strings.ToLower(strings.ReplaceAll(docSuffix, "/", "-"))
		}
		opID := operationID(http.MethodGet, target.DocPath)
		desc := link.Description(langTag)
		if qp := link.SelfQueryParam(); qp != "" {
			links[key] = openAPILink{
				OperationID: opID,
				Parameters:  map[string]string{qp: selfPathExpression(res.Pattern())},
				Description: desc,
			}
			continue
		}
		targetParams := link.Pattern().Params()
		allCovered := true
		for _, p := range targetParams {
			if !slices.Contains(resParams, p) {
				allCovered = false
				break
			}
		}
		if !allCovered {
			continue
		}
		var params map[string]string
		if len(targetParams) > 0 {
			params = make(map[string]string, len(targetParams))
			for _, p := range targetParams {
				params[p.String()] = "$request.path." + p.String()
			}
		}
		links[key] = openAPILink{
			OperationID: opID,
			Parameters:  params,
			Description: desc,
		}
	}
	if len(links) == 0 {
		return nil
	}
	return links
}

func linkKey(rel weblinking.Rel) string {
	s := string(rel)
	if _, after, ok := strings.Cut(s, LinkRelsPath.String()+"/"); ok {
		s = after
	}
	s = strings.TrimPrefix(s, "/")
	return strings.ToLower(strings.ReplaceAll(s, "/", "-"))
}

func selfPathExpression(pattern routepath.Pattern) string {
	s := pattern.String()
	for _, p := range pattern.Params() {
		name := p.String()
		s = strings.ReplaceAll(s, "{"+name+"}", "{$request.path."+name+"}")
	}
	return s
}

func getResponses(get meta.Get, components *openAPIComponents, langTag language.Tag) map[string]openAPIResponse {
	responses := make(map[string]openAPIResponse, 4+len(get.Errors))
	headers := getHeaders(get, components, langTag)

	responses[strconv.Itoa(http.StatusOK)] = openAPIResponse{
		Description: http.StatusText(http.StatusOK),
		Headers:     headers,
		Content:     mediaContentForResponses(get.Responses, components, langTag),
	}

	if supportsConditionalGet(get) {
		responses[strconv.Itoa(http.StatusNotModified)] = openAPIResponse{
			Description: i18n.Translate(langTag, i18n.HTTPNotModified),
			Headers:     headers,
		}
	}

	if supportsEventStream(get) {
		responses[strconv.Itoa(http.StatusNoContent)] = openAPIResponse{
			Description: i18n.Translate(langTag, i18n.HTTPNoContentEventStream),
			Headers:     headers,
		}
	}

	if hasValidatableQueryParams(get.QueryParams) {
		responses[strconv.Itoa(http.StatusUnprocessableEntity)] = validationErrorResponse(langTag)
	}

	for status, errResp := range get.Errors {
		responses[strconv.Itoa(status)] = schemaResponse(
			errResp.Description(langTag),
			mediatype.ProblemJSON,
			errResp.Schema,
		)
	}

	return responses
}

func postHasRequestSchema(post *meta.Post) bool {
	for _, fn := range post.Requests {
		if fn != nil {
			return true
		}
	}
	return false
}

func postResponses(m meta.Meta, res *meta.Resource, components *openAPIComponents, langTag language.Tag) map[string]openAPIResponse {
	post := res.Post
	target := res
	if post.Resource != nil {
		target = m.MustResource(post.Resource)
	}

	responses := make(map[string]openAPIResponse, 5)

	if post.SuccessStatus == http.StatusNoContent {
		headers := map[string]openAPIHeader{
			"Link": linkHeader(components, langTag),
		}
		if len(post.Preferences) > 0 {
			headers["Preference-Applied"] = preferenceAppliedHeader(components)
		}
		responses[strconv.Itoa(http.StatusNoContent)] = openAPIResponse{
			Description: res.ModifiedSuccess(langTag),
			Headers:     headers,
		}
	} else {
		headers := getHeaders(target.Get(), components, langTag)
		if post.SuccessStatus == http.StatusCreated {
			headers["Location"] = components.headerRef("Location", openAPIHeader{
				Schema: schema.From(routepath.Path{}),
			})
			headers["Content-Location"] = components.headerRef("Content-Location", openAPIHeader{
				Schema: schema.From(routepath.Path{}),
			})
		}
		if len(post.Preferences) > 0 {
			headers["Preference-Applied"] = preferenceAppliedHeader(components)
		}
		responses[strconv.Itoa(post.SuccessStatus)] = openAPIResponse{
			Description: res.ModifiedSuccess(langTag),
			Headers:     headers,
			Content:     mediaContentForResponses(target.Get().Responses, components, langTag),
		}
		if post.Preferences.Has(prefer.ReturnMinimal) && post.SuccessStatus != http.StatusCreated {
			minimalHeaders := map[string]openAPIHeader{
				"Link":               linkHeader(components, langTag),
				"Preference-Applied": preferenceAppliedHeader(components),
			}
			responses[strconv.Itoa(http.StatusNoContent)] = openAPIResponse{
				Description: res.ModifiedSuccess(langTag),
				Headers:     minimalHeaders,
			}
		}
	}

	if postHasRequestSchema(post) {
		responses[strconv.Itoa(http.StatusUnprocessableEntity)] = validationErrorResponse(langTag)
	}

	if post.PreconditionRequired {
		addPreconditionResponses(responses, langTag)
	}

	return responses
}

func deleteResponses(delete *meta.Delete, components *openAPIComponents, langTag language.Tag) map[string]openAPIResponse {
	responses := make(map[string]openAPIResponse, 3)
	responses[strconv.Itoa(http.StatusNoContent)] = openAPIResponse{
		Description: delete.Success(langTag),
		Headers: map[string]openAPIHeader{
			"Link": linkHeader(components, langTag),
		},
	}
	if delete.PreconditionRequired {
		addPreconditionResponses(responses, langTag)
	}
	return responses
}

func putResponses(res *meta.Resource, components *openAPIComponents, langTag language.Tag) map[string]openAPIResponse {
	responses := make(map[string]openAPIResponse, 4)
	responses[strconv.Itoa(http.StatusNoContent)] = openAPIResponse{
		Description: res.ModifiedSuccess(langTag),
		Headers:     getHeaders(res.Get(), components, langTag),
	}
	responses[strconv.Itoa(http.StatusUnprocessableEntity)] = validationErrorResponse(langTag)
	if res.Put.PreconditionRequired {
		addPreconditionResponses(responses, langTag)
	}
	return responses
}

func patchResponses(res *meta.Resource, components *openAPIComponents, langTag language.Tag) map[string]openAPIResponse {
	patch := res.Patch
	responses := make(map[string]openAPIResponse, 5)
	headers := getHeaders(res.Get(), components, langTag)
	if len(patch.Preferences) > 0 {
		headers["Preference-Applied"] = preferenceAppliedHeader(components)
	}
	responses[strconv.Itoa(http.StatusOK)] = openAPIResponse{
		Description: res.ModifiedSuccess(langTag),
		Headers:     headers,
		Content:     mediaContentForResponses(res.Get().Responses, components, langTag),
	}
	if patch.Preferences.Has(prefer.ReturnMinimal) {
		minimalHeaders := map[string]openAPIHeader{
			"Link":               linkHeader(components, langTag),
			"Preference-Applied": preferenceAppliedHeader(components),
		}
		responses[strconv.Itoa(http.StatusNoContent)] = openAPIResponse{
			Description: res.ModifiedSuccess(langTag),
			Headers:     minimalHeaders,
		}
	}
	responses[strconv.Itoa(http.StatusUnprocessableEntity)] = validationErrorResponse(langTag)
	if patch.PreconditionRequired {
		addPreconditionResponses(responses, langTag)
	}
	return responses
}

func validationErrorResponse(langTag language.Tag) openAPIResponse {
	return schemaResponse(
		transport.ProblemsErrorsSchema(langTag).Description,
		mediatype.ProblemJSON,
		transport.ProblemErrorsPath,
	)
}

func addPreconditionResponses(responses map[string]openAPIResponse, langTag language.Tag) {
	for _, code := range []int{http.StatusPreconditionFailed, http.StatusPreconditionRequired} {
		responses[strconv.Itoa(code)] = schemaResponse(
			transport.StatusText(langTag, code),
			mediatype.ProblemJSON,
			transport.ProblemGenericPath,
		)
	}
}

func genericResponses(res *meta.Resource, langTag language.Tag) map[string]openAPIResponse {
	codes := []int{http.StatusInternalServerError}
	if len(res.PathParams()) > 0 {
		codes = append(codes, http.StatusNotFound)
	}

	responses := make(map[string]openAPIResponse, len(codes)+1)
	responses["4XX"] = schemaResponse(transport.ProblemGenericSchema(langTag).Description, mediatype.ProblemJSON, transport.ProblemGenericPath)
	for _, code := range codes {
		responses[strconv.Itoa(code)] = schemaResponse(transport.StatusText(langTag, code), mediatype.ProblemJSON, transport.ProblemGenericPath)
	}
	return responses
}

func schemaRef(id routepath.Path) schema.Schema {
	return schema.Ref(id).RewriteRefs(componentSchemaRef)
}

func schemaResponse(description string, mediaType mediatype.Type, schemaPath routepath.Path) openAPIResponse {
	return openAPIResponse{
		Description: description,
		Content: map[string]openAPIMediaType{
			mediaType.Essence(): {
				Schema: schemaRef(schemaPath),
			},
		},
	}
}

func multipartEncoding(root schema.Root) map[string]openAPIEncoding {
	enc := make(map[string]openAPIEncoding)
	for name, prop := range root.Properties {
		if !prop.ContentMediaType.IsZero() {
			enc[name] = openAPIEncoding{
				ContentType: prop.ContentMediaType.String(),
			}
		}
	}
	if len(enc) == 0 {
		return nil
	}
	return enc
}

func mediaContentForResponses(responses meta.Responses, components *openAPIComponents, langTag language.Tag) map[string]openAPIMediaType {
	content := make(map[string]openAPIMediaType, len(responses))
	for _, resp := range responses {
		var s schema.Schema
		switch {
		case resp.Schema != nil:
			s = schemaRef(resp.Schema(langTag).ID)
		case resp.Type == mediatype.LinksetJSON:
			s = components.schemaRef("LinksetJSON", openAPISchema{
				Schema: schema.Schema{Type: schema.Object}.WithDescription(
					i18n.Translate(langTag, i18n.DocsDocResponseTypesLinksetJSON) + " ([RFC 9264](" + rfc9264URL + "))",
				),
				ExternalDocs: &openAPIExternalDocs{
					Description: "RFC 9264",
					URL:         rfc9264URL,
				},
			})
		case resp.Type == mediatype.Linkset:
			s = components.schemaRef("Linkset", openAPISchema{
				Schema: schema.New(schema.String).WithDescription(
					i18n.Translate(langTag, i18n.DocsDocResponseTypesLinkset) + " ([RFC 9264](" + rfc9264URL + "))",
				),
				ExternalDocs: &openAPIExternalDocs{
					Description: "RFC 9264",
					URL:         rfc9264URL,
				},
			})
		case resp.Type.SharesSyntax(mediatype.JSON):
			s = schema.Schema{Type: schema.Object}
		default:
			s = schema.New(schema.String)
		}
		content[resp.Type.Essence()] = openAPIMediaType{Schema: s}
	}
	return content
}

func schemaKey(id routepath.Path) string {
	s := id.String()
	s = strings.TrimPrefix(s, routes.DocsSchemasPrefix.String()+"/")
	s = strings.TrimPrefix(s, routes.DocsPath.String()+"/")
	s = strings.TrimPrefix(s, "/")
	return toPascalCase(s)
}

func toPascalCase(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	upper := true
	for _, r := range s {
		switch r {
		case '/', '-', '_', '.':
			upper = true
		default:
			if upper {
				b.WriteRune(unicode.ToUpper(r))
				upper = false
			} else {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}
