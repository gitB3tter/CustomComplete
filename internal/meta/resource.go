package meta

import (
	"customcomplete/internal/i18n"
	"customcomplete/internal/schema"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

type ResourceConfig struct {
	DocPath         routepath.Path
	Post            *Post
	Patch           *Patch
	Put             *Put
	ModifiedSuccess i18n.TranslateFuncNoArgs
	Delete          *Delete
}

func NewResource(pattern routepath.Pattern, pathParams map[routepath.Param]schema.Schema, title, description i18n.TranslateFuncNoArgs, get Get, links Links, config ResourceConfig) (*Resource, error) {
	if pattern == nil || pattern.IsZero() {
		return nil, fmt.Errorf("pattern invalid")
	}
	if config.DocPath.IsZero() {
		return nil, fmt.Errorf("docPath is zero for pattern %s", pattern)
	}
	if title == nil {
		return nil, fmt.Errorf("title is nil for pattern %s", pattern)
	}
	if description == nil {
		return nil, fmt.Errorf("description is nil for pattern %s", pattern)
	}
	modifiable := config.Post != nil || config.Patch != nil || config.Put != nil
	if modifiable && config.ModifiedSuccess == nil {
		return nil, fmt.Errorf("modifiable resource missing ModifiedSuccess for pattern %s", pattern)
	}
	if config.Delete != nil && config.Delete.Success == nil {
		return nil, fmt.Errorf("deletable resource missing Delete.Success for pattern %s", pattern)
	}
	for _, langTag := range i18n.SupportedLanguages {
		if len(title(langTag)) == 0 {
			return nil, fmt.Errorf("title empty for lang %s", langTag.String())
		}
		if len(description(langTag)) == 0 {
			return nil, fmt.Errorf("description empty for lang %s", langTag.String())
		}
		if modifiable && len(config.ModifiedSuccess(langTag)) == 0 {
			return nil, fmt.Errorf("ModifiedSuccess empty for pattern %s lang %s", pattern, langTag.String())
		}
		if config.Delete != nil && len(config.Delete.Success(langTag)) == 0 {
			return nil, fmt.Errorf("Delete.Success empty for pattern %s lang %s", pattern, langTag.String())
		}
	}
	paramsInPath := pattern.Params()
	if len(pathParams) != len(paramsInPath) {
		return nil, fmt.Errorf("pattern params count mismatch for %s: expected %d, got %d", pattern, len(paramsInPath), len(pathParams))
	}
	for _, param := range paramsInPath {
		if _, ok := pathParams[param]; !ok {
			return nil, fmt.Errorf("schema not passed for param in pattern %s", param)
		}
	}
	if len(get.Responses) == 0 {
		return nil, fmt.Errorf("no GET responses for pattern %s", pattern)
	}
	for _, response := range get.Responses {
		if response.Type.IsZero() {
			return nil, fmt.Errorf("zero media type in GET responses for pattern %s", pattern)
		}
	}
	if config.Put != nil && (len(get.Responses) != 1 || get.Responses[0].Schema == nil || get.MaxContentSize() == 0) {
		return nil, errors.New("PUT only allowed for resource with single Response-Type with max-bytes constraint")
	}
	if config.Post != nil {
		post := *config.Post
		post.Requests = maps.Clone(post.Requests)
		post.Preferences = slices.Clone(post.Preferences)
		if post.SuccessStatus == 0 {
			post.SuccessStatus = http.StatusOK
		}
		if err := post.validate(); err != nil {
			return nil, fmt.Errorf("POST for pattern %s: %w", pattern, err)
		}
		config.Post = &post
	}
	if config.Patch != nil {
		patch := *config.Patch
		patch.ContentTypes = slices.Clone(patch.ContentTypes)
		patch.Preferences = slices.Clone(patch.Preferences)
		if err := patch.validate(); err != nil {
			return nil, fmt.Errorf("PATCH for pattern %s: %w", pattern, err)
		}
		config.Patch = &patch
	}
	if config.Put != nil {
		put := *config.Put
		config.Put = &put
	}
	if config.Delete != nil {
		del := *config.Delete
		if err := del.validate(); err != nil {
			return nil, fmt.Errorf("DELETE for pattern %s: %w", pattern, err)
		}
		config.Delete = &del
	}
	seenQueryParams := make(map[string]struct{}, len(get.QueryParams))
	for _, qp := range get.QueryParams {
		if qp.Name == "" {
			return nil, fmt.Errorf("empty query param name for pattern %s", pattern)
		}
		if _, dup := seenQueryParams[qp.Name]; dup {
			return nil, fmt.Errorf("duplicate query param %q for pattern %s", qp.Name, pattern)
		}
		seenQueryParams[qp.Name] = struct{}{}
		if qp.Description == nil {
			return nil, fmt.Errorf("query param %q description is nil for pattern %s", qp.Name, pattern)
		}
		for _, langTag := range i18n.SupportedLanguages {
			if len(qp.Description(langTag)) == 0 {
				return nil, fmt.Errorf("query param %q description empty for pattern %s lang %s", qp.Name, pattern, langTag)
			}
		}
		if qp.Schema.Type == nil {
			return nil, fmt.Errorf("query param %q schema type is missing for pattern %s", qp.Name, pattern)
		}
		if qp.Schema.Description != "" {
			return nil, fmt.Errorf("query param %q sets Schema.Description (use QueryParam.Description) for pattern %s", qp.Name, pattern)
		}
		if qp.Schema.Type == schema.Integer && qp.Schema.Default != nil {
			def, ok := qp.Schema.Default.(int64)
			if !ok {
				return nil, fmt.Errorf("query param %q integer default must be int64, got %T for pattern %s", qp.Name, qp.Schema.Default, pattern)
			}
			if qp.Schema.Minimum != nil && def < *qp.Schema.Minimum {
				return nil, fmt.Errorf("query param %q default %d < minimum %d for pattern %s", qp.Name, def, *qp.Schema.Minimum, pattern)
			}
			if qp.Schema.Maximum != nil && def > *qp.Schema.Maximum {
				return nil, fmt.Errorf("query param %q default %d > maximum %d for pattern %s", qp.Name, def, *qp.Schema.Maximum, pattern)
			}
		}
		if len(qp.Accepts) > 0 {
			if qp.Schema.Format != schema.FormatURIReference {
				return nil, fmt.Errorf("query param %q sets Accepts without format %q for pattern %s", qp.Name, schema.FormatURIReference, pattern)
			}
			for _, acc := range qp.Accepts {
				if acc == nil || acc.IsZero() {
					return nil, fmt.Errorf("query param %q has nil or zero Accepts pattern for pattern %s", qp.Name, pattern)
				}
			}
		}
	}
	for _, link := range links {
		if link.external {
			path, ok := link.pattern.(routepath.Path)
			if !ok || path.IsZero() {
				return nil, fmt.Errorf("external link (rel %q) requires non-zero path for pattern %s", link.rel, pattern)
			}
			if link.title == nil {
				return nil, fmt.Errorf("external link (rel %q) title is nil for pattern %s", link.rel, pattern)
			}
			for _, langTag := range i18n.SupportedLanguages {
				if len(link.title(langTag)) == 0 {
					return nil, fmt.Errorf("external link (rel %q) title empty for pattern %s lang %s", link.rel, pattern, langTag)
				}
			}
			if link.selfQueryParam != "" || link.conditional {
				return nil, fmt.Errorf("external link (rel %q) cannot set selfQueryParam or Conditional for pattern %s", link.rel, pattern)
			}
			continue
		}
		if link.selfQueryParam != "" && (link.pattern == nil || link.pattern.IsZero() || len(link.pattern.Params()) > 0) {
			return nil, fmt.Errorf("link (rel %q) with selfQueryParam %q requires a static target path for pattern %s", link.rel, link.selfQueryParam, pattern)
		}
	}
	for status, errResp := range get.Errors {
		if status < http.StatusBadRequest || status >= 600 {
			return nil, fmt.Errorf("GET error status %d out of 4xx/5xx range for pattern %s", status, pattern)
		}
		if errResp.Schema.IsZero() {
			return nil, fmt.Errorf("GET error %d schema path is zero for pattern %s", status, pattern)
		}
		if errResp.Description == nil {
			return nil, fmt.Errorf("GET error %d description is nil for pattern %s", status, pattern)
		}
		for _, langTag := range i18n.SupportedLanguages {
			if len(errResp.Description(langTag)) == 0 {
				return nil, fmt.Errorf("GET error %d description empty for pattern %s lang %s", status, pattern, langTag)
			}
		}
	}
	get.Responses = slices.Clone(get.Responses)
	get.QueryParams = slices.Clone(get.QueryParams)
	for i := range get.QueryParams {
		get.QueryParams[i].Accepts = slices.Clone(get.QueryParams[i].Accepts)
	}
	get.Errors = maps.Clone(get.Errors)
	return &Resource{
		pattern:        pattern,
		title:          title,
		description:    description,
		pathParams:     maps.Clone(pathParams),
		get:            get,
		links:          slices.Clone(links),
		ResourceConfig: config,
	}, nil
}

type Resource struct {
	pattern     routepath.Pattern
	title       i18n.TranslateFuncNoArgs
	description i18n.TranslateFuncNoArgs
	pathParams  map[routepath.Param]schema.Schema
	get         Get
	links       Links
	ResourceConfig
}

func (r Resource) Pattern() routepath.Pattern {
	return r.pattern
}

func (r Resource) PathParams() map[routepath.Param]schema.Schema {
	return maps.Clone(r.pathParams)
}

func (r Resource) Links() Links {
	return slices.Clone(r.links)
}

func (r Resource) Title(langTag language.Tag) string {
	return r.title(langTag)
}

func (r Resource) Description(langTag language.Tag) string {
	return r.description(langTag)
}

func (r Resource) PatchSchema(ct mediatype.Type) schema.RootFunc {
	if r.Patch == nil {
		return nil
	}
	if ct == mediatype.MergePatchJSON {
		if getSchema := r.get.Responses.Schema(mediatype.JSON); getSchema != nil {
			return func(langTag language.Tag) schema.Root {
				return getSchema(langTag).AsMergePatch()
			}
		}
	}
	return nil
}

const corsMaxAge = "600"

// CORSHeaders returns the CORS headers for this resource: preflight-only headers
// when preflight is true, and actual-response headers otherwise.
func (r Resource) CORSHeaders(preflight bool) http.Header {
	header := make(http.Header)
	header.Set("Access-Control-Allow-Origin", "*")

	if preflight {
		header.Set("Access-Control-Allow-Methods", r.methods())
		header.Set("Access-Control-Allow-Headers", "*")
		header.Set("Access-Control-Max-Age", corsMaxAge)
		return header
	}

	exposeHeaders := []string{"Allow", "Content-Disposition", "Content-Location", "ETag", "Link", "Location", "Vary"}
	hasPreferences := false
	if r.Post != nil {
		exposeHeaders = append(exposeHeaders, "Accept-Post")
		if len(r.Post.Preferences) > 0 {
			hasPreferences = true
		}
	}
	if r.Patch != nil {
		exposeHeaders = append(exposeHeaders, "Accept-Patch")
		if len(r.Patch.Preferences) > 0 {
			hasPreferences = true
		}
	}
	if hasPreferences {
		exposeHeaders = append(exposeHeaders, "Preference-Applied")
	}

	header.Set("Access-Control-Expose-Headers", strings.Join(exposeHeaders, ", "))
	return header
}

func (r Resource) weblink(path routepath.Path, langTag language.Tag, rel weblinking.Rel) weblinking.Link {
	link := weblinking.New(rel, path.URL()).WithTitle(r.title(langTag))
	if types := r.get.ResponseTypes(); len(types) == 1 {
		link = link.WithType(types[0])
	}
	return link
}

type Link struct {
	rel            weblinking.Rel
	pattern        routepath.Pattern
	description    i18n.TranslateFuncNoArgs
	selfQueryParam string
	conditional    bool
	external       bool
	title          i18n.TranslateFuncNoArgs
	mediaType      mediatype.Type
}

func NewMetaLink(rel weblinking.Rel, pattern routepath.Pattern, description i18n.TranslateFuncNoArgs) Link {
	return Link{
		rel:         rel,
		pattern:     pattern,
		description: description,
	}
}

// NewPathLink constructs a Link targeting a non-Resource path (for example /docs or /docs/specs).
func NewPathLink(rel weblinking.Rel, path routepath.Path, title, description i18n.TranslateFuncNoArgs) Link {
	return Link{
		rel:         rel,
		pattern:     path,
		title:       title,
		description: description,
		external:    true,
	}
}

func (l Link) WithSelfAsQuery(param string) Link {
	l.selfQueryParam = param
	return l
}

func (l Link) Conditional() Link {
	l.conditional = true
	return l
}

func (l Link) WithType(t mediatype.Type) Link {
	l.mediaType = t
	return l
}

func (l Link) SelfQueryParam() string {
	return l.selfQueryParam
}

func (l Link) IsConditional() bool {
	return l.conditional
}

func (l Link) IsExternal() bool {
	return l.external
}

func (l Link) MediaType() mediatype.Type {
	return l.mediaType
}

func (l Link) Title(langTag language.Tag) string {
	if l.title == nil {
		return ""
	}
	return l.title(langTag)
}

func (l Link) Rel() weblinking.Rel {
	return l.rel
}

func (l Link) Pattern() routepath.Pattern {
	return l.pattern
}

func (l Link) Description(langTag language.Tag) string {
	if l.description == nil {
		return ""
	}
	return l.description(langTag)
}

func (l Link) weblink(langTag language.Tag) weblinking.Link {
	link := weblinking.New(l.rel, l.pattern.(routepath.Path).URL()).WithTitle(l.title(langTag))
	if !l.mediaType.IsZero() {
		link = link.WithType(l.mediaType)
	}
	return link
}

type Links []Link
