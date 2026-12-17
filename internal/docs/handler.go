package docs

import (
	"customcomplete/internal/i18n"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	_ "embed"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

var (
	//go:embed collection.html
	collectionHTML string
	//go:embed docs.html
	docsHTML string
	//go:embed docs.md
	docsMD string
)

type docsHandler struct {
	cache map[routepath.Path]transport.PrebakedCachePath
	meta  meta.Meta
}

func (h *docsHandler) Register(mux *transport.Mux) {
	for _, prebaked := range h.cache {
		prebaked.RegisterOn(mux, "")
	}
}

func NewHandler(baseTemplates *ui.BaseTemplates, meta meta.Meta) (*docsHandler, error) {

	handler := &docsHandler{
		cache: make(map[routepath.Path]transport.PrebakedCachePath),
		meta:  meta,
	}

	if err := baseTemplates.WithHTML(docsHTML); err != nil {
		return nil, err
	}
	if err := baseTemplates.WithMarkdown(docsMD); err != nil {
		return nil, err
	}
	schemas, err := handler.initSchemas()
	if err != nil {
		return nil, err
	}
	if err := handler.initSpecs(schemas); err != nil {
		return nil, err
	}
	if err := handler.initLinkRels(baseTemplates); err != nil {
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
			mp := h.meta.MustResource(pat)
			items = append(items, weblinking.New(weblinking.Item, mp.DocPath.URL()).WithTitle(mp.Title(langTag)))
		}
		if specsPath := h.meta.SpecsPath(); !specsPath.IsZero() {
			items = append(items, weblinking.New(weblinking.Item, specsPath.URL()).WithTitle(T(i18n.NavigationDocsSpecs)).WithType(mediatype.OpenAPIJSON))
		}
		items = append(items,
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
	if contentDocs, err := baseTemplates.Prebake(mediatype.HTML, []string{collectionHTML}, data); err != nil {
		return err
	} else {
		h.cache[routes.DocsPath] = transport.NewCachePath(routes.DocsPath, escapes, links).
			With(mediatype.HTML, contentDocs)
	}

	h.cache[routes.DocsPath], err = h.cache[routes.DocsPath].WithLinkset(links)

	return

}
