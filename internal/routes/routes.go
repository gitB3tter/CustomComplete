package routes

import (
	"net/url"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/weblinking"
)

const (
	ApiVersion = "0.1"
)

var (
	RootPath            routepath.Path     = routepath.MustPath("/")
	TextsCollectionPath routepath.Path     = RootPath.MustJoin("texts")
	TextIDParam         routepath.Param    = routepath.MustParam("textID")
	TextsItemPattern    routepath.Template = TextsCollectionPath.MustJoinParam(TextIDParam)
	SuggestionsPath     routepath.Path     = RootPath.MustJoin("suggestions")
	DocsPath            routepath.Path     = routepath.MustPath("/docs")
	DocsSpecsPath       routepath.Path     = routepath.MustPath("/docs/specs")
	// DocsSchemasPrefix is a schema $id prefix, not a registered route.
	DocsSchemasPrefix     routepath.Path = routepath.MustPath("/docs/schemas")
	DocsLinkRelsPath      routepath.Path = DocsPath.MustJoin("rels")
	DocsLinkRelDeleteForm routepath.Path = DocsLinkRelsPath.MustJoin("delete-form")
	RelDeleteForm         weblinking.Rel = weblinking.Rel(DocsLinkRelDeleteForm.String())
)

func InitOrigin(origin *url.URL) {
	if origin == nil {
		panic("routes.InitOrigin: nil origin")
	}
	RelDeleteForm = weblinking.Rel(origin.JoinPath(DocsLinkRelDeleteForm.String()).String())
}
