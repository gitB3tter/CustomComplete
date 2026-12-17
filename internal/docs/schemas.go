package docs

import (
	"customcomplete/internal/i18n"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"customcomplete/internal/transport"
	"encoding/json"
	"maps"
	"slices"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

func (h *docsHandler) initSchemas() (schemas map[routepath.Path]schema.RootFunc, err error) {

	schemaSlice := append(h.meta.Schemas(), slices.Collect(maps.Values(transport.ProblemSchemas()))...)
	schemas = make(map[routepath.Path]schema.RootFunc, len(schemaSlice))

schema:
	for _, rootFunc := range schemaSlice {
		content := make(map[language.Tag][]byte, len(i18n.SupportedLanguages))
		escapes := make(map[language.Tag]weblinking.Link, len(i18n.SupportedLanguages))
		links := make(map[language.Tag]weblinking.Links, len(i18n.SupportedLanguages))
		var path routepath.Path
		for _, langTag := range i18n.SupportedLanguages {
			root := rootFunc(langTag)
			path = root.ID
			if _, exists := h.cache[path]; exists {
				continue schema
			}
			schemas[root.ID] = rootFunc
			content[langTag], err = json.Marshal(root)
			if err != nil {
				return
			}
			upLink := weblinking.New(weblinking.Up, routes.DocsPath.URL()).
				WithTitle(i18n.Translate(langTag, i18n.NavigationDocumentation))
			escapes[langTag] = upLink
			links[langTag] = weblinking.Links{
				weblinking.New(weblinking.Self, path.URL()).WithTitle(root.Title),
				upLink,
			}
		}
		h.cache[path] = transport.NewCachePath(path, escapes, links).
			With(mediatype.SchemaJSON, content)
	}
	return
}
