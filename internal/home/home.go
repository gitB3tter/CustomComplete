package home

import (
	"customcomplete/internal/cache"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/texts"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	_ "embed"
	"net/http"
	"time"

	"golang.org/x/text/language"
)

var (
	//go:embed home.html
	tmpl string
)

type homehandler struct {
	content map[mediatypes.Type]map[language.Tag]transport.PrebakedContent
	meta    meta.Meta
}

func Meta() (meta.Resources, error) {
	metaPath, err := meta.NewResource(
		routes.RootPath,
		nil,
		i18n.T(i18n.NavigationHome),
		i18n.T(i18n.HomeMetaDescription),
		meta.Get{
			Responses: meta.Responses{
				{Type: mediatypes.HTML, EtagStrong: true},
				{Type: mediatypes.LinksetJSON, EtagStrong: true},
				{Type: mediatypes.Linkset, EtagStrong: true},
			},
			CacheControl: cache.Public(time.Hour, 24*time.Hour),
		},
		meta.Links{
			meta.NewPathLink(
				weblinking.ServiceDoc,
				routes.DocsPath,
				i18n.T(i18n.NavigationDocumentation),
				i18n.T(i18n.DocsServiceDocDescription),
			),
			meta.NewPathLink(
				weblinking.ServiceDesc,
				routes.DocsSpecsPath,
				i18n.T(i18n.NavigationDocsSpecs),
				i18n.T(i18n.DocsServiceDescDescription),
			).WithType(mediatypes.OpenAPIJSON),
			meta.NewMetaLink(
				weblinking.Related,
				texts.CollectionPath,
				i18n.T(i18n.DocsDocHomeRelTextsCollection),
			),
			meta.NewMetaLink(
				weblinking.Search,
				routes.SuggestionsPath,
				i18n.T(i18n.DocsDocHomeRelSuggestions),
			),
		},
		meta.ResourceConfig{
			DocPath: routes.DocsPath.Join("home"),
		},
	)
	if err != nil {
		return nil, err
	}
	return meta.Resources{routes.RootPath: metaPath}, nil
}

func (h *homehandler) Register(mux *transport.Mux) {
	root := h.meta.MustResource(routes.RootPath)
	mux.HandleOptions(root, h.options)
	mux.HandleGet(root, h.get)
}

func NewHandler(baseTemplates *ui.BaseTemplates, m meta.Meta) (*homehandler, error) {
	content := map[mediatypes.Type]map[language.Tag]transport.PrebakedContent{
		mediatypes.HTML:        make(map[language.Tag]transport.PrebakedContent, len(i18n.SupportedLanguages)),
		mediatypes.LinksetJSON: make(map[language.Tag]transport.PrebakedContent, len(i18n.SupportedLanguages)),
		mediatypes.Linkset:     make(map[language.Tag]transport.PrebakedContent, len(i18n.SupportedLanguages)),
	}
	data := make(map[language.Tag]any, len(i18n.SupportedLanguages))

	for _, langTag := range i18n.SupportedLanguages {
		res := m.Must(routes.RootPath, langTag, nil)

		data[langTag] = struct {
			Base ui.BaseDataHTML
		}{
			Base: ui.BaseDataHTML{
				Title:           res.Title(),
				Lang:            langTag,
				MetaDescription: res.Description(),
				Links:           res.Links(mediatypes.HTML, nil),
			},
		}

		linkset := res.Links(mediatypes.Linkset, nil).Linkset()
		content[mediatypes.Linkset][langTag] = transport.NewPrebakedContent([]byte(linkset), mediatypes.Linkset)

		linksetJSON, err := res.Links(mediatypes.LinksetJSON, nil).MarshalJSON()
		if err != nil {
			return nil, err
		}
		content[mediatypes.LinksetJSON][langTag] = transport.NewPrebakedContent(linksetJSON, mediatypes.LinksetJSON)
	}

	htmlBytes, err := baseTemplates.Prebake(mediatypes.HTML, []string{tmpl}, data)
	if err != nil {
		return nil, err
	}
	for langTag, b := range htmlBytes {
		content[mediatypes.HTML][langTag] = transport.NewPrebakedContent(b, mediatypes.HTML)
	}

	return &homehandler{content: content, meta: m}, nil
}

func (h *homehandler) get(w http.ResponseWriter, r *http.Request) {
	langTag, responseType, _, proceed := transport.NegotiateMeta(w, r, h.meta, routes.RootPath)
	if !proceed {
		return
	}
	res := h.meta.Must(routes.RootPath, langTag, nil)

	content, ok := h.content[responseType][langTag]
	if !ok {
		panic(transport.ErrUnhandledMediaType(responseType))
	}

	transport.SetHeaders(w.Header(), res.GetHeaders(responseType))
	w.Header().Set("Link", res.Links(responseType, nil).String())
	content.ServeHTTP(w, r)
}

func (h *homehandler) options(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	res := h.meta.Must(routes.RootPath, langTag, nil)
	transport.SetHeaders(w.Header(), res.OptionsHeaders())
	w.Header().Set("Link", res.Links(mediatypes.Type{}, nil).String())
	transport.WriteNoBody(w, http.StatusNoContent)
}
