package meta

import (
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/routes"
	"customcomplete/internal/weblinking"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"strings"

	"golang.org/x/text/language"
)

func (m Meta) mustRequest(pattern httpath.Pattern, langTag language.Tag) request {
	mp := m[pattern]
	if mp == nil {
		panic(fmt.Sprintf("no meta for path %s", pattern))
	}
	req := request{
		meta:    m,
		langTag: langTag,
		path:    mp,
	}
	if path, ok := pattern.(httpath.Path); ok {
		req.selfPath = path
	}
	return req
}

type request struct {
	meta         Meta
	langTag      language.Tag
	path         *Path
	params       map[httpath.PathParam]string
	selfPath     httpath.Path
	responseType mediatypes.Type
}

func (r request) Escape() weblinking.Link {
	if link, ok := r.escape(r.path, 0); ok {
		return link
	}
	return r.meta.rootLink(r.langTag)
}

func (r request) Title() string {
	return r.path.title(r.langTag)
}

func (r request) Description() string {
	return r.path.description(r.langTag)
}

func (r request) Path() httpath.Path {
	if r.selfPath.IsZero() {
		panic(fmt.Sprintf("meta: path %s requires params before Path()", r.path.pattern))
	}
	return r.selfPath
}

type LinkExpand struct {
	Params map[httpath.PathParam]string
	Title  string
}

func (r request) headers() http.Header {
	header := make(http.Header)
	if post := r.path.Post; post != nil {
		header.Set("Accept-Post", post.ContentTypes().Sorted().String())
	}
	if patch := r.path.Patch; patch != nil {
		header.Set("Accept-Patch", patch.ContentTypes.Sorted().String())
	}
	header.Set("Allow", r.path.methods())
	return header
}

func (r request) links(expand map[httpath.Pattern][]LinkExpand) (links weblinking.Links) {
	if !r.selfPath.IsZero() {
		links = append(
			links,
			weblinking.New(weblinking.Self, r.selfPath.URL()).
				WithTitle(r.path.title(r.langTag)),
		)
		if r.responseType.IsZero() {
			links = append(links, weblinking.AllAlternates(r.selfPath.URL(), i18n.SupportedLanguages, r.path.get.ResponseTypes()...)...)
		} else {
			links = append(links, weblinking.Alternates(r.selfPath.URL(), r.langTag, r.responseType, i18n.SupportedLanguages, r.path.get.ResponseTypes()...)...)
		}
	}

	T := i18n.Func(r.langTag)
	if !r.path.DocPath.IsZero() {
		links = append(
			links,
			weblinking.New(weblinking.DescribedBy, r.path.DocPath.URL()).
				WithTitle(T(i18n.NavigationDocumentation)),
		)
	}
	if !r.path.SpecPath.IsZero() {
		links = append(
			links,
			weblinking.New(weblinking.DescribedBy, r.path.SpecPath.URL()).
				WithTitle(T(i18n.NavigationDocsSpecs)).
				WithType(mediatypes.OpenAPIJSON),
		)
	}
	if !r.responseType.IsZero() {
		if schemaFunc := r.path.get.Responses.Schema(r.responseType); schemaFunc != nil {
			schema := schemaFunc(r.langTag)
			links = append(
				links,
				weblinking.New(weblinking.DescribedBy, schema.ID.URL()).
					WithTitle(T(i18n.NavigationDocsSchemas)).
					WithType(mediatypes.SchemaJSON),
			)
		}
	}

	for _, metaLink := range r.path.links {
		target, ok := r.meta[metaLink.pattern]
		if !ok {
			continue
		}

		if path, ok := metaLink.pattern.(httpath.Path); ok {
			links = append(links, target.weblink(path, r.langTag, metaLink.rel))
			continue
		}

		// fan out
		if replaces, ok := expand[metaLink.pattern]; ok {
			if len(replaces) == 0 {
				continue
			}
			for _, replace := range replaces {
				expandedPath, err := metaLink.pattern.Expand(mergeParams(r.params, replace.Params))
				if err != nil {
					slog.Warn("meta: skipping link expansion", "path", metaLink.pattern, "err", err)
					continue
				}
				link := target.weblink(expandedPath, r.langTag, metaLink.rel)
				if replace.Title != "" {
					link = link.WithTitle(replace.Title)
				}
				links = append(links, link)
			}
			continue
		}

		// 1-1 replace with request params
		if len(r.params) > 0 {
			expandedPath, err := metaLink.pattern.Expand(r.params)
			if err != nil {
				if e, ok := errors.AsType[*httpath.ExpandError](err); !ok || len(e.Invalid) > 0 {
					slog.Warn("meta: skipping link expansion", "path", metaLink.pattern, "err", err)
				}
				continue
			}
			links = append(links, target.weblink(expandedPath, r.langTag, metaLink.rel))
		}
	}
	return
}

func mergeParams(base, override map[httpath.PathParam]string) map[httpath.PathParam]string {
	if len(base) == 0 {
		return override
	}
	if len(override) == 0 {
		return base
	}
	merged := make(map[httpath.PathParam]string, len(base)+len(override))
	maps.Copy(merged, base)
	maps.Copy(merged, override)
	return merged
}

func (r request) withResponseType(responseType mediatypes.Type) request {
	r.responseType = responseType
	return r
}

func (r request) mustWithParams(params map[httpath.PathParam]string) request {
	selfPath, err := r.path.pattern.Expand(params)
	if err != nil {
		panic(fmt.Sprintf("meta: %v", err))
	}
	r.params = maps.Clone(params)
	r.selfPath = selfPath
	return r
}

func (r request) weblink(pattern httpath.Pattern, target httpath.Path, rel weblinking.Rel) weblinking.Link {
	if mp := r.meta[pattern]; mp != nil {
		return mp.weblink(target, r.langTag, rel)
	}
	return weblinking.New(rel, target.URL())
}

const maxDepthEscape = 3

func (r request) escape(mp *Path, depth int) (weblinking.Link, bool) {
	if depth >= maxDepthEscape || mp == nil {
		return weblinking.Link{}, false
	}

	var fallback weblinking.Link
	var parameterized []httpath.Pattern
	var err error
	for _, metaLink := range mp.links {
		if metaLink.rel != weblinking.About && metaLink.rel != weblinking.Up {
			continue
		}
		path, ok := metaLink.pattern.(httpath.Path)
		if !ok {
			if len(r.params) == 0 {
				parameterized = append(parameterized, metaLink.pattern)
				continue
			}
			if path, err = metaLink.pattern.Expand(r.params); err != nil {
				parameterized = append(parameterized, metaLink.pattern)
				continue
			}
		}
		link := r.weblink(metaLink.pattern, path, metaLink.rel)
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
		if link, ok := r.escape(r.meta[candidate], depth+1); ok {
			return link, true
		}
	}
	return weblinking.Link{}, false
}

func (m Meta) MustGet(path httpath.Pattern, langTag language.Tag) RequestGet {
	if m[path] == nil {
		panic(fmt.Sprintf("no meta for path %s", path))
	}
	return RequestGet{
		request: m.mustRequest(path, langTag),
	}
}

type RequestGet struct {
	request
}

func (rg RequestGet) WithParams(params map[httpath.PathParam]string) RequestGet {
	rg.request = rg.mustWithParams(params)
	return rg
}

func (rg RequestGet) WithResponseType(responseType mediatypes.Type) RequestGet {
	rg.request = rg.request.withResponseType(responseType)
	return rg
}

const maxDepthAncestors = 10

func (rg RequestGet) Ancestors() weblinking.Links {
	if rg.path.pattern == routes.RootPath {
		return nil
	}

	metaPath := rg.path
	var ancestors weblinking.Links
	for i := 0; i < maxDepthAncestors && metaPath.pattern != routes.RootPath; i++ {
		var next *Path
		var rel weblinking.Rel
		for _, ml := range metaPath.links {
			if ml.rel == weblinking.Up || ml.rel == weblinking.About {
				if candidate, ok := rg.meta[ml.pattern]; ok {
					next = candidate
					rel = ml.rel
					break
				}
			}
		}
		if next == nil {
			break
		}
		metaPath = next

		linkPath, ok := metaPath.pattern.(httpath.Path)
		if !ok {
			var err error
			linkPath, err = metaPath.pattern.Expand(rg.params)
			if err != nil {
				break
			}
		}

		ancestors = append(ancestors, metaPath.weblink(linkPath, rg.langTag, rel))
	}

	slices.Reverse(ancestors)
	return weblinking.Ancestors(ancestors...)
}

func (rg RequestGet) Links(expand map[httpath.Pattern][]LinkExpand) weblinking.Links {
	return rg.links(expand)
}

func (rg RequestGet) Headers() http.Header {
	if rg.responseType.IsZero() {
		panic(fmt.Sprintf("meta: responseType not set for %s before Headers()", rg.path.pattern))
	}
	header := rg.headers()
	if rg.path.get.Responses.ConsumesCookie(rg.responseType) {
		header.Set("Vary", "Accept, Cookie")
	} else {
		header.Set("Vary", "Accept")
	}
	if cc := rg.path.get.CacheControlFor(rg.responseType); cc != "" {
		header.Set("Cache-Control", cc.String())
	}
	return header
}

func (rg RequestGet) ResponseTypes() mediatypes.Types {
	return rg.path.get.ResponseTypes()
}

func (m Meta) MustOptions(path httpath.Pattern, langTag language.Tag) RequestOptions {
	if m[path] == nil {
		panic(fmt.Sprintf("no meta for path %s", path))
	}
	return RequestOptions{
		m.mustRequest(path, langTag),
	}
}

type RequestOptions struct {
	request
}

func (ro RequestOptions) WithParams(params map[httpath.PathParam]string) RequestOptions {
	ro.request = ro.mustWithParams(params)
	return ro
}

func (ro RequestOptions) Headers() http.Header {
	header := ro.headers()

	header.Set("Access-Control-Allow-Origin", "*")
	header.Set("Access-Control-Allow-Methods", ro.path.methods())
	header.Set("Access-Control-Allow-Headers", "*")

	exposeHeaders := []string{"Allow", "Content-Disposition", "Content-Location", "ETag", "Link", "Location", "Vary"}
	hasPreferences := false
	if ro.path.Post != nil {
		exposeHeaders = append(exposeHeaders, "Accept-Post")
		if len(ro.path.Post.Preferences) > 0 {
			hasPreferences = true
		}
	}
	if ro.path.Patch != nil {
		exposeHeaders = append(exposeHeaders, "Accept-Patch")
		if len(ro.path.Patch.Preferences) > 0 {
			hasPreferences = true
		}
	}
	if hasPreferences {
		exposeHeaders = append(exposeHeaders, "Preference-Applied")
	}

	header.Set("Access-Control-Expose-Headers", strings.Join(exposeHeaders, ", "))

	return header
}

func (ro RequestOptions) Links() weblinking.Links {
	return ro.links(nil)
}

func (m Meta) MustPost(path httpath.Pattern, langTag language.Tag) RequestPost {
	mp := m[path]
	if mp == nil || mp.Post == nil {
		panic(fmt.Sprintf("no POST meta for path %s", path))
	}
	return RequestPost{
		request: m.mustRequest(path, langTag),
	}
}

type RequestPost struct {
	request
	appliedPreferences Preferences
}

func (rp RequestPost) WithParams(params map[httpath.PathParam]string) RequestPost {
	rp.request = rp.mustWithParams(params)
	return rp
}

func (rp RequestPost) WithResponseType(responseType mediatypes.Type) RequestPost {
	rp.request = rp.request.withResponseType(responseType)
	return rp
}

func filterPreferences(h http.Header, allowed Preferences) Preferences {
	var supported Preferences
	for _, pref := range ParsePreferences(h) {
		if slices.Contains(allowed, pref) {
			supported = append(supported, pref)
		}
	}
	return supported
}

func applyPreferences(current, allowed Preferences, method string, pattern httpath.Pattern, prefs ...Preference) Preferences {
	applied := slices.Clone(current)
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

func setPreferenceHeaders(header http.Header, supported, applied Preferences) {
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

func (rp RequestPost) WithAppliedPreferences(prefs ...Preference) RequestPost {
	rp.appliedPreferences = applyPreferences(rp.appliedPreferences, rp.path.Post.Preferences, http.MethodPost, rp.path.pattern, prefs...)
	return rp
}

func (rp RequestPost) Preferences(h http.Header) Preferences {
	return filterPreferences(h, rp.path.Post.Preferences)
}

func (rp RequestPost) Escape() weblinking.Link {
	if !rp.selfPath.IsZero() {
		return rp.path.weblink(rp.selfPath, rp.langTag, weblinking.Up)
	}
	return rp.request.Escape()
}

func (rp RequestPost) SuccessStatus() int {
	return rp.path.Post.SuccessStatus
}

func (rp RequestPost) resourcePath() httpath.Pattern {
	if rp.path.Post.Resource != nil {
		return rp.path.Post.Resource
	}
	return rp.path.pattern
}

func (rp RequestPost) ResourceGet() RequestGet {
	resPath := rp.resourcePath()
	rg := rp.meta.MustGet(resPath, rp.langTag)
	if resPath == rp.path.pattern && len(rp.params) > 0 {
		rg = rg.WithParams(rp.params)
	}
	return rg
}

func (rp RequestPost) Headers() http.Header {
	resPath := rp.resourcePath()

	var header http.Header
	if resPath == rp.path.pattern {
		header = rp.headers()
	} else {
		header = make(http.Header)
	}

	setPreferenceHeaders(header, rp.path.Post.Preferences, rp.appliedPreferences)

	if !rp.responseType.IsZero() {
		if res := rp.meta[resPath]; res != nil {
			if cc := res.get.CacheControlFor(rp.responseType); cc != "" {
				header.Set("Cache-Control", cc.String())
			}
		}
	}

	return header
}

func (m Meta) MustPatch(path httpath.Pattern, langTag language.Tag) RequestPatch {
	mp := m[path]
	if mp == nil || mp.Patch == nil {
		panic(fmt.Sprintf("no PATCH meta for path %s", path))
	}
	return RequestPatch{
		request: m.mustRequest(path, langTag),
	}
}

type RequestPatch struct {
	request
	appliedPreferences Preferences
}

func (rp RequestPatch) WithParams(params map[httpath.PathParam]string) RequestPatch {
	rp.request = rp.mustWithParams(params)
	return rp
}

func (rp RequestPatch) WithResponseType(responseType mediatypes.Type) RequestPatch {
	rp.request = rp.request.withResponseType(responseType)
	return rp
}

func (rp RequestPatch) WithAppliedPreferences(prefs ...Preference) RequestPatch {
	rp.appliedPreferences = applyPreferences(rp.appliedPreferences, rp.path.Patch.Preferences, http.MethodPatch, rp.path.pattern, prefs...)
	return rp
}

func (rp RequestPatch) Preferences(h http.Header) Preferences {
	return filterPreferences(h, rp.path.Patch.Preferences)
}

func (rp RequestPatch) Escape() weblinking.Link {
	if !rp.selfPath.IsZero() {
		return rp.path.weblink(rp.selfPath, rp.langTag, weblinking.Up)
	}
	return rp.request.Escape()
}

func (rp RequestPatch) ResourceGet() RequestGet {
	rg := rp.meta.MustGet(rp.path.pattern, rp.langTag)
	if len(rp.params) > 0 {
		rg = rg.WithParams(rp.params)
	}
	return rg
}

func (rp RequestPatch) Headers() http.Header {
	header := rp.headers()
	setPreferenceHeaders(header, rp.path.Patch.Preferences, rp.appliedPreferences)

	if !rp.responseType.IsZero() {
		if cc := rp.path.get.CacheControlFor(rp.responseType); cc != "" {
			header.Set("Cache-Control", cc.String())
		}
	}

	return header
}

func (m Meta) MustPut(path httpath.Pattern, langTag language.Tag) RequestPut {
	mp := m[path]
	if mp == nil || mp.Put == nil {
		panic(fmt.Sprintf("no PUT meta for path %s", path))
	}
	return RequestPut{
		request: m.mustRequest(path, langTag),
	}
}

type RequestPut struct {
	request
}

func (rp RequestPut) WithParams(params map[httpath.PathParam]string) RequestPut {
	rp.request = rp.mustWithParams(params)
	return rp
}

func (rp RequestPut) Headers() http.Header {
	return rp.headers()
}

func (rp RequestPut) Links(expand map[httpath.Pattern][]LinkExpand) weblinking.Links {
	return rp.links(expand)
}

func (m Meta) MustDelete(path httpath.Pattern, langTag language.Tag) RequestDelete {
	mp := m[path]
	if mp == nil || mp.Delete == nil {
		panic(fmt.Sprintf("no DELETE meta for path %s", path))
	}
	return RequestDelete{
		request: m.mustRequest(path, langTag),
	}
}

type RequestDelete struct {
	request
}

func (rd RequestDelete) WithParams(params map[httpath.PathParam]string) RequestDelete {
	rd.request = rd.mustWithParams(params)
	return rd
}

func (rd RequestDelete) Escape() weblinking.Link {
	if !rd.selfPath.IsZero() {
		return rd.path.weblink(rd.selfPath, rd.langTag, weblinking.Up)
	}
	return rd.request.Escape()
}

func (rd RequestDelete) ResourceGet() RequestGet {
	rg := rd.meta.MustGet(rd.path.pattern, rd.langTag)
	if len(rd.params) > 0 {
		rg = rg.WithParams(rd.params)
	}
	return rg
}

func (rd RequestDelete) RedirectPath() httpath.Path {
	redirect := rd.path.Delete.Redirect
	if path, ok := redirect.(httpath.Path); ok {
		return path
	}
	expanded, err := redirect.Expand(rd.params)
	if err != nil {
		panic(fmt.Sprintf("meta: expand DELETE redirect %s: %v", redirect, err))
	}
	return expanded
}

func (rd RequestDelete) Links() weblinking.Links {
	redirect := rd.path.Delete.Redirect
	redirectPath := rd.RedirectPath()
	var links weblinking.Links
	for _, metaLink := range rd.path.links {
		if metaLink.pattern == redirect {
			links = append(links, rd.weblink(redirect, redirectPath, metaLink.rel))
		}
	}
	if len(links) == 0 {
		return weblinking.Links{rd.weblink(redirect, redirectPath, weblinking.Up)}
	}
	return links
}
