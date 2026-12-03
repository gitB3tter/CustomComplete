package routes

import (
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/weblinking"

	"golang.org/x/text/language"
)

var (
	RootPath        httpath.Path = httpath.MustPath("/")
	SuggestionsPath httpath.Path = RootPath.Join("suggestions")
	DocsPath        httpath.Path = httpath.MustPath("/docs")
	DocsSpecsPath   httpath.Path = httpath.MustPath("/docs/specs")
	DocsSchemasPath httpath.Path = httpath.MustPath("/docs/schemas")
)

func RootLinkLang(langTag language.Tag) weblinking.Link {
	return weblinking.New(weblinking.Up, RootPath.URL()).WithTitle(i18n.Translate(langTag, i18n.NavigationHome))
}
