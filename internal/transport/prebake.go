package transport

import (
	"customcomplete/internal/cache"
	"customcomplete/internal/conditional"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/weblinking"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"time"

	"golang.org/x/text/language"
)

func NewPrebakedContent(b []byte, typ mediatypes.Type) PrebakedContent {
	return PrebakedContent{
		body:          b,
		etag:          conditional.GetEtagStrongBytes(b),
		contentLength: len(b),
		contentType:   typ,
	}
}

type PrebakedContent struct {
	body          []byte
	etag          conditional.ETagStrong
	contentLength int
	contentType   mediatypes.Type
}

func (content PrebakedContent) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("ETag", conditional.ETag(content.etag))
	if conditional.ETagMatchWeak(r.Header.Values("If-None-Match"), content.etag) {
		WriteNoBody(w, http.StatusNotModified)
		return
	}
	Write(r.Context(), w, content.body, content.contentType, http.StatusOK)
}

func NewCachePath(path httpath.Path, escape map[language.Tag]weblinking.Link, links map[language.Tag]weblinking.Links) (cache PrebakedCachePath) {
	cache.path = path
	cache.escape = escape
	cache.links = links
	cache.content = make(map[mediatypes.Type]map[language.Tag]PrebakedContent)
	return
}

type PrebakedCachePath struct {
	content map[mediatypes.Type]map[language.Tag]PrebakedContent
	links   map[language.Tag]weblinking.Links
	escape  map[language.Tag]weblinking.Link
	path    httpath.Path
}

func (path PrebakedCachePath) With(typ mediatypes.Type, output map[language.Tag][]byte) PrebakedCachePath {
	path = path.add(output, typ)
	return path
}

func (path PrebakedCachePath) WithLinkset(links map[language.Tag]weblinking.Links) (PrebakedCachePath, error) {
	path.content[mediatypes.Linkset] = make(map[language.Tag]PrebakedContent)
	path.content[mediatypes.LinksetJSON] = make(map[language.Tag]PrebakedContent)
	for _, langTag := range i18n.SupportedLanguages {
		path.content[mediatypes.Linkset][langTag] = NewPrebakedContent([]byte(links[langTag].Linkset()), mediatypes.Linkset)
		b, err := links[langTag].MarshalJSON()
		if err != nil {
			return PrebakedCachePath{}, err
		}
		path.content[mediatypes.LinksetJSON][langTag] = NewPrebakedContent(b, mediatypes.LinksetJSON)
	}
	return path, nil
}

func (path PrebakedCachePath) GetSize(typ mediatypes.Type, langTag language.Tag) (int, bool) {
	_, ok := path.content[typ]
	if !ok {
		return 0, false
	}
	content, ok := path.content[typ][langTag]
	if !ok {
		return 0, false
	}
	return content.contentLength, true
}

var (
	prebakedCORSPreflight = http.Header{
		"Access-Control-Allow-Origin":  {"*"},
		"Access-Control-Allow-Methods": {"GET, HEAD, OPTIONS"},
		"Access-Control-Allow-Headers": {"*"},
		"Access-Control-Max-Age":       {"600"},
	}
	prebakedCORSActual = http.Header{
		"Access-Control-Allow-Origin":   {"*"},
		"Access-Control-Expose-Headers": {"Allow, ETag, Link, Vary"},
	}
)

func (path PrebakedCachePath) RegisterOn(mux *Mux, pattern string) {
	if pattern == "" {
		pattern = path.path.String()
	}
	if pattern == "/" {
		pattern = "/{$}"
	}
	mux.handleWithCORS(pattern, http.MethodGet, NoBody(path.get), prebakedCORSPreflight, prebakedCORSActual)
	mux.handleWithCORS(pattern, http.MethodOptions, NoBody(path.options), prebakedCORSPreflight, prebakedCORSActual)
}

func (path PrebakedCachePath) options(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())

	SetAllowRead(w)
	w.Header().Set("Link", append(
		slices.Clone(path.links[langTag]),
		weblinking.AllAlternates(path.path.URL(), i18n.SupportedLanguages, path.supportedTypes()...)...,
	).String())

	WriteNoBody(w, http.StatusNoContent)
}

func (path PrebakedCachePath) get(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	responseType, proceed := NegotiateOr406(w, r, path.escape[langTag], path.supportedTypes())
	if !proceed {
		return
	}
	content, ok := path.content[responseType][langTag]
	if !ok {
		InternalError(w, r, fmt.Errorf("No content for type %s lang %s", responseType.String(), langTag.String()), path.escape[langTag])
		return
	}
	w.Header().Set("Cache-Control", cache.Public(time.Hour, time.Hour*24).String())
	w.Header().Set("Link", append(
		slices.Clone(path.links[langTag]),
		weblinking.Alternates(path.path.URL(), langTag, responseType, i18n.SupportedLanguages, path.supportedTypes()...)...,
	).String())
	content.ServeHTTP(w, r)
}

func (path PrebakedCachePath) add(bakedGood map[language.Tag][]byte, typ mediatypes.Type) PrebakedCachePath {
	path.content[typ] = make(map[language.Tag]PrebakedContent)
	for lang, b := range bakedGood {
		path.content[typ][lang] = NewPrebakedContent(b, typ)
	}
	return path
}

func (path PrebakedCachePath) supportedTypes() mediatypes.Types {
	return mediatypes.Types(slices.Collect(maps.Keys(path.content))).Sorted()
}

type PrebakedCache map[httpath.Path]PrebakedCachePath
