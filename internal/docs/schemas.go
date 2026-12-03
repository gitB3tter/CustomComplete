package docs

import (
	"cmp"
	"customcomplete/internal/errs"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	"encoding/json"
	"slices"

	"golang.org/x/text/language"
)

type schemaEntry struct {
	path   httpath.Path
	titles map[language.Tag]string
}

func (h *docsHandler) initSchemas(baseTemplates *ui.BaseTemplates) (err error) {
	var entries []schemaEntry

	for rootFunc := range h.meta.Schemas() {
		content := make(map[language.Tag][]byte, len(i18n.SupportedLanguages))
		titles := make(map[language.Tag]string, len(i18n.SupportedLanguages))
		var path httpath.Path
		skip := false
		for _, langTag := range i18n.SupportedLanguages {
			root := rootFunc(langTag)
			if path.IsZero() {
				path = root.ID
				if path.IsZero() {
					skip = true
					break
				}
				if _, exists := h.cache[path]; exists {
					skip = true
					break
				}
			}
			title := root.Title
			if title == "" {
				title = path.String()
			}
			titles[langTag] = title
			content[langTag], err = json.Marshal(root)
			if err != nil {
				return err
			}
		}
		if skip || path.IsZero() {
			continue
		}

		escapes := make(map[language.Tag]weblinking.Link, len(i18n.SupportedLanguages))
		links := make(map[language.Tag]weblinking.Links, len(i18n.SupportedLanguages))
		for _, langTag := range i18n.SupportedLanguages {
			T := i18n.Func(langTag)
			upLink := weblinking.New(weblinking.Up, routes.DocsSchemasPath.URL()).
				WithTitle(T(i18n.NavigationDocsSchemas))
			escapes[langTag] = upLink
			links[langTag] = weblinking.Links{
				weblinking.New(weblinking.Self, path.URL()).WithTitle(titles[langTag]),
				upLink,
			}
		}
		h.cache[path] = transport.NewCachePath(path, escapes, links).
			With(mediatypes.SchemaJSON, content)
		entries = append(entries, schemaEntry{path: path, titles: titles})
	}

	for _, ps := range []struct {
		path httpath.Path
		fn   schema.RootFunc
	}{
		{transport.ProblemGenericPath, transport.ProblemGenericSchema},
		{transport.ProblemErrorsPath, transport.ProblemsErrorsSchema},
		{errs.SchemaPath, errs.Schema},
	} {
		titles := make(map[language.Tag]string, len(i18n.SupportedLanguages))
		for _, langTag := range i18n.SupportedLanguages {
			title := ps.fn(langTag).Title
			if title == "" {
				title = ps.path.String()
			}
			titles[langTag] = title
		}
		entries = append(entries, schemaEntry{path: ps.path, titles: titles})
	}

	slices.SortFunc(entries, func(a, b schemaEntry) int {
		return cmp.Compare(a.path.String(), b.path.String())
	})

	escapes := make(map[language.Tag]weblinking.Link, len(i18n.SupportedLanguages))
	indexLinks := make(map[language.Tag]weblinking.Links, len(i18n.SupportedLanguages))
	data := make(map[language.Tag]any, len(i18n.SupportedLanguages))
	for _, langTag := range i18n.SupportedLanguages {
		T := i18n.Func(langTag)
		itemLinks := make(weblinking.Links, 0, len(entries))
		for _, e := range entries {
			itemLinks = append(itemLinks, weblinking.New(weblinking.Item, e.path.URL()).
				WithTitle(e.titles[langTag]).
				WithType(mediatypes.SchemaJSON))
		}
		docsLink := weblinking.New(weblinking.Up, routes.DocsPath.URL()).
			WithTitle(T(i18n.NavigationDocumentation))
		homeLink := weblinking.New(weblinking.Up, routes.RootPath.URL()).
			WithTitle(T(i18n.NavigationHome))
		escapes[langTag] = docsLink
		data[langTag] = collection{
			Base: ui.BaseDataHTML{
				Title:       T(i18n.NavigationDocsSchemas),
				Lang:        langTag,
				Breadcrumbs: weblinking.Ancestors(homeLink, docsLink),
			},
			Items: itemLinks,
		}
		indexLinks[langTag] = append(
			slices.Clone(itemLinks),
			weblinking.New(weblinking.Self, routes.DocsSchemasPath.URL()).WithTitle(T(i18n.NavigationDocsSchemas)),
			docsLink,
		)
	}

	content, err := baseTemplates.Prebake(mediatypes.HTML, []string{collectionHTML}, data)
	if err != nil {
		return err
	}
	cachePath, err := transport.NewCachePath(routes.DocsSchemasPath, escapes, indexLinks).
		With(mediatypes.HTML, content).
		WithLinkset(indexLinks)
	if err != nil {
		return err
	}
	h.cache[routes.DocsSchemasPath] = cachePath
	return nil
}
