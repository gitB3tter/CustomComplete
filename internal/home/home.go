package home

import (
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

func Meta() (meta.Meta, error) {
	metaPath, err := meta.NewMetaPath(
		routes.RootPath,
		nil,
		i18n.T(i18n.NavigationHome),
		i18n.T(i18n.HomeMetaDescription),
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
				weblinking.Collection,
				texts.CollectionPath,
				i18n.T(i18n.DocsDocHomeRelTextsCollection),
			),
			meta.NewMetaLink(
				weblinking.Search,
				routes.SuggestionsPath,
				i18n.T(i18n.DocsDocHomeRelSuggestions),
			),
			meta.NewMetaLink(
				weblinking.ServiceDoc,
				routes.DocsPath,
				i18n.T(i18n.DocsServiceDocDescription),
			),
			meta.NewMetaLink(
				weblinking.ServiceDesc,
				routes.DocsSpecsPath,
				i18n.T(i18n.DocsServiceDescDescription),
			),
		},
		meta.MetaPathConfig{
			DocPath:  routes.DocsPath.Join("home"),
			SpecPath: routes.DocsSpecsPath,
		},
	)
	if err != nil {
		return nil, err
	}
	return meta.Meta{routes.RootPath: metaPath}, nil
}

func (h *homehandler) Register(mux *transport.Mux) {
	root := h.meta.MustPath(routes.RootPath)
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
		metaGet := m.MustGet(routes.RootPath, langTag)

		data[langTag] = struct {
			Base ui.BaseDataHTML
		}{
			Base: ui.BaseDataHTML{
				Title:           metaGet.Title(),
				Lang:            langTag,
				MetaDescription: metaGet.Description(),
				Links:           metaGet.WithResponseType(mediatypes.HTML).Links(nil),
			},
		}

		linkset := metaGet.WithResponseType(mediatypes.Linkset).Links(nil).Linkset()
		content[mediatypes.Linkset][langTag] = transport.NewPrebakedContent([]byte(linkset), mediatypes.Linkset)

		linksetJSON, err := metaGet.WithResponseType(mediatypes.LinksetJSON).Links(nil).MarshalJSON()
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
	langTag := i18n.LangTagFromContext(r.Context())
	metaGet := h.meta.MustGet(routes.RootPath, langTag)

	responseType, proceed := transport.NegotiateOr406(w, r, metaGet.Escape(), metaGet.ResponseTypes())
	if !proceed {
		return
	}
	metaGet = metaGet.WithResponseType(responseType)

	content, ok := h.content[responseType][langTag]
	if !ok {
		panic(transport.ErrUnhandledMediaType(responseType))
	}

	transport.SetHeaders(w.Header(), metaGet.Headers())
	w.Header().Set("Link", metaGet.Links(nil).String())
	content.ServeHTTP(w, r)
}

func (h *homehandler) options(w http.ResponseWriter, r *http.Request) {
	metaOptions := h.meta.MustOptions(routes.RootPath, i18n.LangTagFromContext(r.Context()))
	transport.SetHeaders(w.Header(), metaOptions.Headers())
	w.Header().Set("Link", metaOptions.Links().String())
	transport.WriteNoBody(r.Context(), w, http.StatusNoContent)
}
