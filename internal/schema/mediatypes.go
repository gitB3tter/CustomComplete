package schema

import (
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"

	"golang.org/x/text/language"
)

var (
	meta = map[mediatypes.Type]TypeMeta{
		mediatypes.JSON: {
			Label:     "JSON",
			Extension: "json",
		},
		mediatypes.OpenAPIJSON: {
			Label:     "OpenAPI (JSON)",
			Extension: "openapi.json",
		},
		mediatypes.LinksetJSON: {
			Label:     "Linkset (JSON)",
			Extension: "linkset.json",
		},
		mediatypes.MergePatchJSON: {
			Label:     "JSON Merge Patch",
			Extension: "merge-patch.json",
		},
		mediatypes.ProblemJSON: {
			Label:     "Problem Details (JSON)",
			Extension: "problem.json",
		},
		mediatypes.SchemaJSON: {
			Label:     "JSON Schema",
			Extension: "schema.json",
		},
		mediatypes.HTML: {
			Label:     "HTML",
			Extension: "html",
		},
		mediatypes.Markdown: {
			Label:     "Markdown",
			Extension: "md",
		},
		mediatypes.Linkset: {
			Label:     "Linkset",
			Extension: "linkset.txt",
		},
		mediatypes.MultipartForm: {
			Label:     "Multipart form data",
			Extension: "multipart",
		},
		mediatypes.TextEventStream: {
			Label:     "Server-Sent Events (SSE)",
			Extension: "sse.txt",
		},
		mediatypes.TextPlain: {
			Label:     "Plain Text",
			Extension: "txt",
		},
		mediatypes.URLEncoded: {
			Label:     "URL-encoded form",
			Extension: "urlencoded.txt",
		},
	}
)

type TypeMeta struct {
	Label     string
	Extension string
}

func Meta(langTag language.Tag, mediaType mediatypes.Type) (TypeMeta, bool) {
	meta, ok := meta[mediaType]
	if !ok || langTag == language.English {
		return meta, ok
	}

	T := i18n.Func(langTag)

	switch mediaType {
	case mediatypes.TextPlain:
		return TypeMeta{
			Label:     T(i18n.CommonTypeLabelPlainText),
			Extension: meta.Extension,
		}, ok
	case mediatypes.MultipartForm:
		return TypeMeta{
			Label:     T(i18n.CommonTypeLabelMultipartForm),
			Extension: meta.Extension,
		}, ok
	case mediatypes.URLEncoded:
		return TypeMeta{
			Label:     T(i18n.CommonTypeLabelURLEncodedForm),
			Extension: meta.Extension,
		}, ok
	default:
		return meta, ok
	}
}
