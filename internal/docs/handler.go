package docs

import (
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	_ "embed"
	"errors"
	"time"

	"golang.org/x/text/language"
)

func Meta() (meta.Meta, error) {
	T := i18n.T

	var errs []error
	out := make(meta.Meta)
	add := func(mp *meta.Path, err error) {
		if err != nil {
			errs = append(errs, err)
			return
		}
		out[mp.Pattern()] = mp
	}

	add(
		meta.NewMetaPath(
			routes.DocsPath,
			nil,
			T(i18n.NavigationDocumentation),
			T(i18n.DocsServiceDocDescription),
			meta.Get{
				Responses: meta.Responses{
					{Type: mediatypes.HTML},
					{Type: mediatypes.LinksetJSON},
					{Type: mediatypes.Linkset},
				},
				CacheControl: meta.CachePublic(time.Hour, 24*time.Hour),
			},
			meta.Links{
				meta.NewMetaLink(
					weblinking.Up,
					routes.RootPath,
					T(i18n.DocsDocHomeDescription),
				),
			},
			meta.MetaPathConfig{},
		),
	)
	add(
		meta.NewMetaPath(
			routes.DocsSpecsPath,
			nil,
			T(i18n.NavigationDocsSpecs),
			T(i18n.DocsServiceDescDescription),
			meta.Get{
				Responses: meta.Responses{
					{Type: mediatypes.OpenAPIJSON},
				},
				CacheControl: meta.CachePublic(time.Hour, 24*time.Hour),
			},
			meta.Links{
				meta.NewMetaLink(
					weblinking.Up,
					routes.DocsPath,
					T(i18n.DocsServiceDocDescription),
				),
			},
			meta.MetaPathConfig{},
		),
	)

	return out, errors.Join(errs...)
}

var (
	//go:embed collection.html
	collectionHTML string
	//go:embed docs.html
	docsHTML string
	//go:embed docs.md
	docsMD string
)

type docsHandler struct {
	cache map[httpath.Path]transport.PrebakedCachePath
	meta  meta.Meta
}

func (h *docsHandler) Register(mux *transport.Mux) {
	for _, prebaked := range h.cache {
		prebaked.RegisterOn(mux, "")
	}
}

func NewHandler(baseTemplates *ui.BaseTemplates, meta meta.Meta) (*docsHandler, error) {

	handler := &docsHandler{
		cache: make(map[httpath.Path]transport.PrebakedCachePath),
		meta:  meta,
	}

	if err := baseTemplates.WithHTML(docsHTML); err != nil {
		return nil, err
	}
	if err := baseTemplates.WithMarkdown(docsMD); err != nil {
		return nil, err
	}
	if err := handler.initSchemas(baseTemplates); err != nil {
		return nil, err
	}
	if err := handler.initSpecs(); err != nil {
		return nil, err
	}
	if err := handler.initLinkRels(baseTemplates); err != nil {
		return nil, err
	}
	if err := handler.initProblems(); err != nil {
		return nil, err
	}
	if err := handler.initResources(baseTemplates); err != nil {
		return nil, err
	}
	if err := handler.initRoot(baseTemplates); err != nil {
		return nil, err
	}

	return handler, nil
}

func (h *docsHandler) initRoot(baseTemplates *ui.BaseTemplates) (err error) {

	escapes := make(map[language.Tag]weblinking.Link)

	data := make(map[language.Tag]any)
	links := make(map[language.Tag]weblinking.Links)
	patterns := h.meta.SortedPatterns()

	for _, langTag := range i18n.SupportedLanguages {
		T := i18n.Func(langTag)

		var items weblinking.Links
		for _, pat := range patterns {
			mp := h.meta[pat]
			if mp == nil || mp.DocPath.IsZero() {
				continue
			}
			items = append(items, weblinking.New(weblinking.Item, mp.DocPath.URL()).WithTitle(mp.Title(langTag)))
		}
		items = append(items,
			weblinking.New(weblinking.Item, routes.DocsSpecsPath.URL()).WithTitle(T(i18n.NavigationDocsSpecs)).WithType(mediatypes.OpenAPIJSON),
			weblinking.New(weblinking.Item, routes.DocsSchemasPath.URL()).WithTitle(T(i18n.NavigationDocsSchemas)),
			weblinking.New(weblinking.Item, LinkRelsPath.URL()).WithTitle(T(i18n.NavigationDocsRels)),
		)
		links[langTag] = items

		homeLink := weblinking.New(weblinking.Up, routes.RootPath.URL()).WithTitle(T(i18n.NavigationHome))
		escapes[langTag] = homeLink

		data[langTag] = collection{
			Base: ui.BaseDataHTML{
				Title: T(i18n.NavigationDocumentation),
				Breadcrumbs: weblinking.Links{
					homeLink,
				},
				Lang: langTag,
			},
			Items: links[langTag],
		}

		links[langTag] = append(links[langTag],
			weblinking.New(weblinking.Self, routes.DocsPath.URL()).WithTitle(T(i18n.NavigationDocumentation)),
			homeLink,
		)
	}
	if contentDocs, err := baseTemplates.Prebake(mediatypes.HTML, []string{collectionHTML}, data); err != nil {
		return err
	} else {
		h.cache[routes.DocsPath] = transport.NewCachePath(routes.DocsPath, escapes, links).
			With(mediatypes.HTML, contentDocs)
	}

	h.cache[routes.DocsPath], err = h.cache[routes.DocsPath].WithLinkset(links)

	return

}
