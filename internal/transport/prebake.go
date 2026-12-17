package transport

import (
	"customcomplete/internal/cache"
	"customcomplete/internal/i18n"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/conditional"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

func NewPrebakedContent(b []byte, typ mediatype.Type) PrebakedContent {
	return PrebakedContent{
		body:          b,
		etag:          conditional.StrongETagFromBytes(b),
		contentLength: len(b),
		contentType:   typ,
	}
}

type PrebakedContent struct {
	body          []byte
	etag          conditional.StrongETag
	contentLength int
	contentType   mediatype.Type
}

func (content PrebakedContent) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("ETag", content.etag.String())
	if conditional.IfNoneMatch(r.Header.Values("If-None-Match"), content.etag) {
		WriteNoBody(w, http.StatusNotModified)
		return
	}
	Write(r.Context(), w, content.body, content.contentType, http.StatusOK)
}

func NewCachePath(path routepath.Path, escape map[language.Tag]weblinking.Link, links map[language.Tag]weblinking.Links) (cache PrebakedCachePath) {
	cache.path = path
	cache.escape = escape
	cache.links = links
	cache.content = make(map[mediatype.Type]map[language.Tag]PrebakedContent)
	return
}

type PrebakedCachePath struct {
	content map[mediatype.Type]map[language.Tag]PrebakedContent
	links   map[language.Tag]weblinking.Links
	escape  map[language.Tag]weblinking.Link
	path    routepath.Path
}

func (path PrebakedCachePath) With(typ mediatype.Type, output map[language.Tag][]byte) PrebakedCachePath {
	path = path.add(output, typ)
	return path
}

func (path PrebakedCachePath) WithLinkset(links map[language.Tag]weblinking.Links) (PrebakedCachePath, error) {
	path.content[mediatype.Linkset] = make(map[language.Tag]PrebakedContent)
	path.content[mediatype.LinksetJSON] = make(map[language.Tag]PrebakedContent)
	for _, langTag := range i18n.SupportedLanguages {
		path.content[mediatype.Linkset][langTag] = NewPrebakedContent([]byte(links[langTag].Linkset()), mediatype.Linkset)
		b, err := links[langTag].MarshalJSON()
		if err != nil {
			return PrebakedCachePath{}, err
		}
		path.content[mediatype.LinksetJSON][langTag] = NewPrebakedContent(b, mediatype.LinksetJSON)
	}
	return path, nil
}

func (path PrebakedCachePath) GetSize(typ mediatype.Type, langTag language.Tag) (int, bool) {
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

func (path PrebakedCachePath) add(bakedGood map[language.Tag][]byte, typ mediatype.Type) PrebakedCachePath {
	path.content[typ] = make(map[language.Tag]PrebakedContent)
	for lang, b := range bakedGood {
		path.content[typ][lang] = NewPrebakedContent(b, typ)
	}
	return path
}

func (path PrebakedCachePath) supportedTypes() mediatype.Types {
	return mediatype.Types(slices.Collect(maps.Keys(path.content))).Sorted()
}

type PrebakedCache map[routepath.Path]PrebakedCachePath
