package meta

import (
	"customcomplete/internal/errs"
	"customcomplete/internal/i18n"
	"customcomplete/internal/schema"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/prefer"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

func (m Meta) Escape(pattern routepath.Pattern, langTag language.Tag) weblinking.Link {
	resource := m.resources[pattern]
	if resource == nil {
		panic(fmt.Sprintf("no meta for pattern %s", pattern))
	}
	return Instance{
		meta:     m,
		langTag:  langTag,
		resource: resource,
	}.Escape()
}

func (m Meta) Must(pattern routepath.Pattern, langTag language.Tag, params map[routepath.Param]string) Instance {
	resource := m.resources[pattern]
	if resource == nil {
		panic(fmt.Sprintf("no meta for pattern %s", pattern))
	}
	selfPath, err := pattern.Expand(params)
	if err != nil {
		panic(fmt.Sprintf("meta: %v", err))
	}
	return Instance{
		meta:     m,
		langTag:  langTag,
		resource: resource,
		params:   maps.Clone(params),
		selfPath: selfPath,
	}
}

type Instance struct {
	meta     Meta
	langTag  language.Tag
	resource *Resource
	params   map[routepath.Param]string
	selfPath routepath.Path
}

type LinkExpand struct {
	Params map[routepath.Param]string
	Title  string
}

func (in Instance) Path() routepath.Path {
	return in.selfPath
}

func (in Instance) Title() string {
	return in.resource.title(in.langTag)
}

func (in Instance) Description() string {
	return in.resource.description(in.langTag)
}

func (in Instance) Link(rel weblinking.Rel) weblinking.Link {
	return in.resource.weblink(in.selfPath, in.langTag, rel)
}

func (in Instance) Escape() weblinking.Link {
	if link, ok := in.escape(in.resource, 0); ok {
		return link
	}
	return in.meta.rootLink(in.langTag)
}

const maxDepthEscape = 3

func (in Instance) escape(mp *Resource, depth int) (weblinking.Link, bool) {
	if depth >= maxDepthEscape || mp == nil {
		return weblinking.Link{}, false
	}

	var fallback weblinking.Link
	var parameterized []routepath.Pattern
	var err error
	for _, metaLink := range mp.links {
		if metaLink.external {
			continue
		}
		if metaLink.rel != weblinking.About && metaLink.rel != weblinking.Up && metaLink.rel != weblinking.Collection {
			continue
		}
		path, ok := metaLink.pattern.(routepath.Path)
		if !ok {
			if len(in.params) == 0 {
				parameterized = append(parameterized, metaLink.pattern)
				continue
			}
			if path, err = metaLink.pattern.Expand(in.params); err != nil {
				parameterized = append(parameterized, metaLink.pattern)
				continue
			}
		}
		link := in.weblink(metaLink.pattern, path, metaLink.rel)
		if metaLink.rel == weblinking.About {
			return link, true
		}
		if fallback.IsZero() {
			fallback = link
		}
	}
	if !fallback.IsZero() {
		return fallback, true
	}

	for _, candidate := range parameterized {
		if link, ok := in.escape(in.meta.resources[candidate], depth+1); ok {
			return link, true
		}
	}
	return weblinking.Link{}, false
}

const maxDepthAncestors = 10

func (in Instance) Ancestors() weblinking.Links {
	rootPath := in.meta.RootPath()
	if in.resource.pattern == rootPath {
		return nil
	}

	metaPath := in.resource
	var ancestors weblinking.Links
	for i := 0; i < maxDepthAncestors && metaPath.pattern != rootPath; i++ {
		next, rel, ok := in.meta.Parent(metaPath)
		if !ok {
			break
		}
		metaPath = next

		linkPath, ok := metaPath.pattern.(routepath.Path)
		if !ok {
			var err error
			linkPath, err = metaPath.pattern.Expand(in.params)
			if err != nil {
				break
			}
		}

		ancestors = append(ancestors, metaPath.weblink(linkPath, in.langTag, rel))
	}

	slices.Reverse(ancestors)
	return weblinking.Ancestors(ancestors...)
}

func (in Instance) ResponseTypes() mediatype.Types {
	return in.resource.get.ResponseTypes()
}

func (in Instance) Links(responseType mediatype.Type, expand map[routepath.Pattern][]LinkExpand) (links weblinking.Links) {
	links = append(
		links,
		weblinking.New(weblinking.Self, in.selfPath.URL()).
			WithTitle(in.resource.title(in.langTag)),
	)
	if responseType.IsZero() {
		links = append(links, weblinking.AllAlternates(in.selfPath.URL(), i18n.SupportedLanguages, in.resource.get.ResponseTypes()...)...)
	} else {
		links = append(links, weblinking.Alternates(in.selfPath.URL(), in.langTag, responseType, i18n.SupportedLanguages, in.resource.get.ResponseTypes()...)...)
	}

	T := i18n.Func(in.langTag)
	links = append(
		links,
		weblinking.New(weblinking.DescribedBy, in.resource.DocPath.URL()).
			WithTitle(T(i18n.NavigationDocumentation)),
	)
	if specsPath := in.meta.SpecsPath(); !specsPath.IsZero() {
		links = append(
			links,
			weblinking.New(weblinking.DescribedBy, specsPath.URL()).
				WithTitle(T(i18n.NavigationDocsSpecs)).
				WithType(mediatype.OpenAPIJSON),
		)
	}
	if !responseType.IsZero() {
		if schemaFunc := in.resource.get.Responses.Schema(responseType); schemaFunc != nil {
			s := schemaFunc(in.langTag)
			links = append(
				links,
				weblinking.New(weblinking.DescribedBy, s.ID.URL()).
					WithTitle(T(i18n.NavigationDocsSchemas)).
					WithType(mediatype.SchemaJSON),
			)
		}
	}

	for _, metaLink := range in.resource.links {
		if metaLink.external {
			links = append(links, metaLink.weblink(in.langTag))
			continue
		}
		target := in.meta.MustResource(metaLink.pattern)

		if metaLink.selfQueryParam != "" {
			path, ok := metaLink.pattern.(routepath.Path)
			if !ok {
				continue
			}
			if replaces, hasExpand := expand[metaLink.pattern]; hasExpand {
				for _, replace := range replaces {
					link := target.weblink(path, in.langTag, metaLink.rel).
						WithQueryVal(metaLink.selfQueryParam, in.selfPath.String())
					if replace.Title != "" {
						link = link.WithTitle(replace.Title)
					}
					links = append(links, link)
				}
				continue
			}
			if metaLink.conditional {
				continue
			}
			links = append(links, target.weblink(path, in.langTag, metaLink.rel).
				WithQueryVal(metaLink.selfQueryParam, in.selfPath.String()))
			continue
		}

		if path, ok := metaLink.pattern.(routepath.Path); ok {
			if replaces, hasExpand := expand[metaLink.pattern]; hasExpand {
				if len(replaces) == 0 {
					continue
				}
				for _, replace := range replaces {
					link := target.weblink(path, in.langTag, metaLink.rel)
					if replace.Title != "" {
						link = link.WithTitle(replace.Title)
					}
					links = append(links, link)
				}
				continue
			}
			if metaLink.conditional {
				continue
			}
			links = append(links, target.weblink(path, in.langTag, metaLink.rel))
			continue
		}

		// fan out
		if replaces, ok := expand[metaLink.pattern]; ok {
			if len(replaces) == 0 {
				continue
			}
			for _, replace := range replaces {
				expandedPath, err := metaLink.pattern.Expand(mergeParams(in.params, replace.Params))
				if err != nil {
					slog.Warn("meta: skipping link expansion", "pattern", metaLink.pattern, "err", err)
					continue
				}
				link := target.weblink(expandedPath, in.langTag, metaLink.rel)
				if replace.Title != "" {
					link = link.WithTitle(replace.Title)
				}
				links = append(links, link)
			}
			continue
		}

		if metaLink.conditional {
			continue
		}

		// 1-1 replace with instance params
		if len(in.params) > 0 {
			expandedPath, err := metaLink.pattern.Expand(in.params)
			if err != nil {
				if e, ok := errors.AsType[*routepath.ExpandError](err); !ok || len(e.Invalid) > 0 {
					slog.Warn("meta: skipping link expansion", "pattern", metaLink.pattern, "err", err)
				}
				continue
			}
			links = append(links, target.weblink(expandedPath, in.langTag, metaLink.rel))
		}
	}

	return
}

func mergeParams(base, override map[routepath.Param]string) map[routepath.Param]string {
	if len(base) == 0 {
		return override
	}
	if len(override) == 0 {
		return base
	}
	merged := make(map[routepath.Param]string, len(base)+len(override))
	maps.Copy(merged, base)
	maps.Copy(merged, override)
	return merged
}

func (in Instance) weblink(pattern routepath.Pattern, target routepath.Path, rel weblinking.Rel) weblinking.Link {
	if mp := in.meta.resources[pattern]; mp != nil {
		return mp.weblink(target, in.langTag, rel)
	}
	return weblinking.New(rel, target.URL())
}

func (in Instance) queryParam(name string) QueryParam {
	qp, ok := in.resource.get.QueryParam(name)
	if !ok {
		panic(fmt.Sprintf("meta: undeclared query param %q for %s", name, in.resource.pattern))
	}
	return qp
}

// HasQueryParam reports whether name is present in q.
// Panics if name is not declared in the resource's Get.QueryParams.
func (in Instance) HasQueryParam(q url.Values, name string) bool {
	in.queryParam(name)
	return q.Has(name)
}

// QueryString returns the value of query param name from q.
// Panics if name is not declared in the resource's Get.QueryParams.
func (in Instance) QueryString(q url.Values, name string) string {
	in.queryParam(name)
	return q.Get(name)
}

// QueryInt parses and validates an integer query param against its declared
// Required, Default, Minimum, and Maximum constraints.
// Present-but-empty values (?name=) fail with *errs.Coded (CodeType).
// Returns errors as *errs.Coded.
// Panics if name is undeclared or its schema type is not schema.Integer.
func (in Instance) QueryInt(q url.Values, name string) (int64, error) {
	qp := in.queryParam(name)
	if qp.Schema.Type != schema.Integer {
		panic(fmt.Sprintf("meta: query param %q for %s is not an integer", name, in.resource.pattern))
	}
	if !q.Has(name) {
		if qp.Required {
			return 0, new(errs.Required())
		}
		if qp.Schema.Default != nil {
			return qp.Schema.Default.(int64), nil
		}
		return 0, nil
	}
	val, err := strconv.ParseInt(q.Get(name), 10, 64)
	if err != nil {
		return 0, new(errs.Type(schema.Integer, schema.String))
	}
	if qp.Schema.Minimum != nil && val < *qp.Schema.Minimum {
		return 0, new(errs.Minimum(*qp.Schema.Minimum, val))
	}
	if qp.Schema.Maximum != nil && val > *qp.Schema.Maximum {
		return 0, new(errs.Maximum(*qp.Schema.Maximum, val))
	}
	return val, nil
}

// MatchQueryParam matches the value of query param name against its declared
// Accepts patterns. Returns (nil, nil, false) when empty or unmatched.
// Panics if name is undeclared or declares no Accepts patterns.
func (in Instance) MatchQueryParam(q url.Values, name string) (routepath.Pattern, map[routepath.Param]string, bool) {
	qp := in.queryParam(name)
	if len(qp.Accepts) == 0 {
		panic(fmt.Sprintf("meta: query param %q for %s declares no Accepts patterns", name, in.resource.pattern))
	}
	raw := q.Get(name)
	if raw == "" {
		return nil, nil, false
	}
	for _, pat := range qp.Accepts {
		if params, ok := pat.Match(raw); ok {
			return pat, params, true
		}
	}
	return nil, nil, false
}

func (in Instance) headers() http.Header {
	header := make(http.Header)
	if post := in.resource.Post; post != nil {
		header.Set("Accept-Post", post.ContentTypes().Sorted().String())
	}
	if patch := in.resource.Patch; patch != nil {
		header.Set("Accept-Patch", patch.ContentTypes.Sorted().String())
	}
	header.Set("Allow", in.resource.methods())
	return header
}

func (in Instance) GetHeaders(responseType mediatype.Type) http.Header {
	if responseType.IsZero() {
		panic(fmt.Sprintf("meta: zero responseType for %s GetHeaders()", in.resource.pattern))
	}
	header := in.headers()
	header.Set("Vary", "Accept")
	if cc := in.resource.get.CacheControlFor(responseType); cc != "" {
		header.Set("Cache-Control", cc.String())
	}
	return header
}

func (in Instance) OptionsHeaders() http.Header {
	return in.headers()
}

func (in Instance) PutHeaders() http.Header {
	if in.resource.Put == nil {
		panic(fmt.Sprintf("no PUT meta for pattern %s", in.resource.pattern))
	}
	return in.headers()
}

func (in Instance) PostPreferences(h http.Header) prefer.Preferences {
	if in.resource.Post == nil {
		panic(fmt.Sprintf("no POST meta for pattern %s", in.resource.pattern))
	}
	return filterPreferences(h, in.resource.Post.Preferences)
}

func (in Instance) PostSuccessStatus() int {
	if in.resource.Post == nil {
		panic(fmt.Sprintf("no POST meta for pattern %s", in.resource.pattern))
	}
	return in.resource.Post.SuccessStatus
}

func (in Instance) PostHeaders(responseType mediatype.Type, location routepath.Path, applied ...prefer.Preference) http.Header {
	if in.resource.Post == nil {
		panic(fmt.Sprintf("no POST meta for pattern %s", in.resource.pattern))
	}
	validated := validatePreferences(in.resource.Post.Preferences, http.MethodPost, in.resource.pattern, applied...)

	resPath := in.resource.pattern
	if in.resource.Post.Resource != nil {
		resPath = in.resource.Post.Resource
	}

	var header http.Header
	if resPath == in.resource.pattern {
		header = in.headers()
	} else {
		header = make(http.Header)
	}

	setPreferenceHeaders(header, in.resource.Post.Preferences, validated)

	if in.resource.Post.SuccessStatus == http.StatusCreated {
		if location.IsZero() {
			panic(fmt.Sprintf("meta: zero location for %s PostHeaders()", in.resource.pattern))
		}
		if _, ok := resPath.Match(location.String()); !ok {
			panic(fmt.Sprintf("meta: wrong location for %s PostHeaders(), %s expected", in.resource.pattern, resPath.String()))
		}
		header.Set("Location", location.String())
		if !responseType.IsZero() {
			header.Set("Content-Location", location.String())
		}
	} else if !location.IsZero() {
		panic(fmt.Sprintf("meta: unexpected location for %s PostHeaders() with status %d", in.resource.pattern, in.resource.Post.SuccessStatus))
	}

	if !responseType.IsZero() {
		if res := in.meta.resources[resPath]; res != nil {
			if cc := res.get.CacheControlFor(responseType); cc != "" {
				header.Set("Cache-Control", cc.String())
			}
		}
	}

	return header
}

func (in Instance) PatchPreferences(h http.Header) prefer.Preferences {
	if in.resource.Patch == nil {
		panic(fmt.Sprintf("no PATCH meta for pattern %s", in.resource.pattern))
	}
	return filterPreferences(h, in.resource.Patch.Preferences)
}

func (in Instance) PatchHeaders(responseType mediatype.Type, applied ...prefer.Preference) http.Header {
	if in.resource.Patch == nil {
		panic(fmt.Sprintf("no PATCH meta for pattern %s", in.resource.pattern))
	}
	validated := validatePreferences(in.resource.Patch.Preferences, http.MethodPatch, in.resource.pattern, applied...)

	header := in.headers()
	setPreferenceHeaders(header, in.resource.Patch.Preferences, validated)

	if !responseType.IsZero() {
		if cc := in.resource.get.CacheControlFor(responseType); cc != "" {
			header.Set("Cache-Control", cc.String())
		}
	}

	return header
}

func (in Instance) ModifiedSuccess() string {
	if in.resource.ModifiedSuccess == nil {
		panic(fmt.Sprintf("no ModifiedSuccess for pattern %s", in.resource.pattern))
	}
	return in.resource.ModifiedSuccess(in.langTag)
}

func (in Instance) DeleteSuccess() string {
	if in.resource.Delete == nil || in.resource.Delete.Success == nil {
		panic(fmt.Sprintf("no Delete.Success for pattern %s", in.resource.pattern))
	}
	return in.resource.Delete.Success(in.langTag)
}

func (in Instance) DeleteRedirectPath() routepath.Path {
	if in.resource.Delete == nil {
		panic(fmt.Sprintf("no DELETE meta for pattern %s", in.resource.pattern))
	}
	redirect := in.resource.Delete.Redirect
	if path, ok := redirect.(routepath.Path); ok {
		return path
	}
	expanded, err := redirect.Expand(in.params)
	if err != nil {
		panic(fmt.Sprintf("meta: expand DELETE redirect %s: %v", redirect, err))
	}
	return expanded
}

func (in Instance) DeleteLinks() weblinking.Links {
	if in.resource.Delete == nil {
		panic(fmt.Sprintf("no DELETE meta for pattern %s", in.resource.pattern))
	}
	redirect := in.resource.Delete.Redirect
	redirectPath := in.DeleteRedirectPath()
	var links weblinking.Links
	for _, metaLink := range in.resource.links {
		if !metaLink.external && metaLink.pattern == redirect {
			links = append(links, in.weblink(redirect, redirectPath, metaLink.rel))
		}
	}
	if len(links) == 0 {
		return weblinking.Links{in.weblink(redirect, redirectPath, weblinking.Up)}
	}
	return links
}

func filterPreferences(h http.Header, allowed prefer.Preferences) prefer.Preferences {
	var supported prefer.Preferences
	for _, pref := range prefer.Parse(h.Values("Prefer")) {
		if slices.Contains(allowed, pref) {
			supported = append(supported, pref)
		}
	}
	return supported
}

func validatePreferences(allowed prefer.Preferences, method string, pattern routepath.Pattern, prefs ...prefer.Preference) prefer.Preferences {
	var applied prefer.Preferences
	for _, pref := range prefs {
		if !slices.Contains(allowed, pref) {
			panic(fmt.Sprintf("meta: preference %q not supported for %s %s", pref, method, pattern))
		}
		if !slices.Contains(applied, pref) {
			applied = append(applied, pref)
		}
	}
	return applied
}

func setPreferenceHeaders(header http.Header, supported, applied prefer.Preferences) {
	vary := []string{"Accept"}
	if len(supported) > 0 {
		vary = append(vary, "Prefer")
	}
	header.Set("Vary", strings.Join(vary, ", "))

	if len(applied) > 0 {
		appliedStrs := make([]string, 0, len(applied))
		for _, pref := range applied {
			appliedStrs = append(appliedStrs, string(pref))
		}
		header.Set("Preference-Applied", strings.Join(appliedStrs, ", "))
	}
}
