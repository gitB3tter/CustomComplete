package routes

import (
	"customcomplete/internal/httpath"
)

const (
	ApiVersion = "0.1"
)

var (
	RootPath            httpath.Path         = httpath.MustPath("/")
	TextsCollectionPath httpath.Path         = RootPath.Join("texts")
	TextIDParam         httpath.PathParam    = httpath.MustPathParam("textID")
	TextsItemPattern    httpath.PathTemplate = TextsCollectionPath.JoinParam(TextIDParam)
	SuggestionsPath     httpath.Path         = RootPath.Join("suggestions")
	DocsPath            httpath.Path         = httpath.MustPath("/docs")
	DocsSpecsPath       httpath.Path         = httpath.MustPath("/docs/specs")
	// DocsSchemasPrefix is a schema $id prefix, not a registered route.
	DocsSchemasPrefix httpath.Path = httpath.MustPath("/docs/schemas")
)
