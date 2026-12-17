package docs

import (
	"customcomplete/internal/i18n"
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
	LinkRelsPath      routepath.Path = routes.DocsLinkRelsPath
	LinkRelDeleteForm routepath.Path = routes.DocsLinkRelDeleteForm
)

var (
	//go:embed linkrels/delete-form.tmpl.html
	linkRelsDeleteFormHTML string
	linkRelsTemplatesHTML  = map[routepath.Path][]string{
		LinkRelDeleteForm: {linkRelsDeleteFormHTML},
		LinkRelsPath:      {collectionHTML},
	}
)

func (h *docsHandler) initLinkRels(baseTemplates *ui.BaseTemplates) (err error) {
	escapes := make(map[routepath.Path]map[language.Tag]weblinking.Link)
	links := make(map[routepath.Path]map[language.Tag]weblinking.Links)
	data := make(map[routepath.Path]map[language.Tag]any)
	for path := range linkRelsTemplatesHTML {
		escapes[path] = make(map[language.Tag]weblinking.Link)
		links[path] = make(map[language.Tag]weblinking.Links)
		data[path] = make(map[language.Tag]any)
	}

	for _, langTag := range i18n.SupportedLanguages {
		T := i18n.Func(langTag)
		docsLink := weblinking.New(weblinking.Up, routes.DocsPath.URL()).WithTitle(T(i18n.NavigationDocumentation))
		relsLink := weblinking.New(weblinking.Up, LinkRelsPath.URL()).WithTitle(T(i18n.NavigationDocsRels))
		deleteFormItem := weblinking.New(weblinking.Item, LinkRelDeleteForm.URL()).WithTitle(T(i18n.NavigationDocsDeleteForm))

		escapes[LinkRelsPath][langTag] = docsLink
		escapes[LinkRelDeleteForm][langTag] = relsLink

		links[LinkRelsPath][langTag] = weblinking.Links{
			deleteFormItem,
			weblinking.New(weblinking.Self, LinkRelsPath.URL()).WithTitle(T(i18n.NavigationDocsRels)),
			docsLink,
		}
		links[LinkRelDeleteForm][langTag] = weblinking.Links{
			weblinking.New(weblinking.Self, LinkRelDeleteForm.URL()).WithTitle(T(i18n.NavigationDocsDeleteForm)),
			relsLink,
		}

		data[LinkRelDeleteForm][langTag] = struct {
			Base ui.BaseDataHTML
		}{
			Base: ui.BaseDataHTML{
				Title: T(i18n.NavigationDocsDeleteForm),
				Lang:  langTag,
				Breadcrumbs: weblinking.Ancestors(
					weblinking.New(weblinking.Up, routes.RootPath.URL()).WithTitle(T(i18n.NavigationHome)),
					docsLink,
					relsLink,
				),
			},
		}
		data[LinkRelsPath][langTag] = collection{
			Base: ui.BaseDataHTML{
				Title:           T(i18n.NavigationDocsRels),
				MetaDescription: T(i18n.DocsRelsCollectionMetaDescription),
				Lang:            langTag,
				Breadcrumbs: weblinking.Ancestors(
					weblinking.New(weblinking.Up, routes.RootPath.URL()).WithTitle(T(i18n.NavigationHome)),
					docsLink,
				),
			},
			Items: weblinking.Links{
				deleteFormItem,
			},
		}
	}

	if contentLinkRels, err := baseTemplates.Prebake(mediatype.HTML, linkRelsTemplatesHTML[LinkRelsPath], data[LinkRelsPath]); err != nil {
		return err
	} else {
		h.cache[LinkRelsPath] = transport.NewCachePath(LinkRelsPath, escapes[LinkRelsPath], links[LinkRelsPath]).
			With(mediatype.HTML, contentLinkRels)
	}

	if contentLinkRelDeleteForm, err := baseTemplates.Prebake(mediatype.HTML, linkRelsTemplatesHTML[LinkRelDeleteForm], data[LinkRelDeleteForm]); err != nil {
		return err
	} else {
		h.cache[LinkRelDeleteForm] = transport.NewCachePath(LinkRelDeleteForm, escapes[LinkRelDeleteForm], links[LinkRelDeleteForm]).
			With(mediatype.HTML, contentLinkRelDeleteForm)
	}

	return
}
