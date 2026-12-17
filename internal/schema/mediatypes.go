package schema

import (
	"customcomplete/internal/i18n"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

var (
	meta = map[mediatype.Type]TypeMeta{
		mediatype.JSON: {
			Label:     "JSON",
			Extension: "json",
		},
		mediatype.OpenAPIJSON: {
			Label:     "OpenAPI (JSON)",
			Extension: "openapi.json",
		},
		mediatype.LinksetJSON: {
			Label:     "Linkset (JSON)",
			Extension: "linkset.json",
		},
		mediatype.MergePatchJSON: {
			Label:     "JSON Merge Patch",
			Extension: "merge-patch.json",
		},
		mediatype.ProblemJSON: {
			Label:     "Problem Details (JSON)",
			Extension: "problem.json",
		},
		mediatype.SchemaJSON: {
			Label:     "JSON Schema",
			Extension: "schema.json",
		},
		mediatype.HTML: {
			Label:     "HTML",
			Extension: "html",
		},
		mediatype.Markdown: {
			Label:     "Markdown",
			Extension: "md",
		},
		mediatype.Linkset: {
			Label:     "Linkset",
			Extension: "linkset.txt",
		},
		mediatype.MultipartForm: {
			Label:     "Multipart form data",
			Extension: "multipart",
		},
		mediatype.TextEventStream: {
			Label:     "Server-Sent Events (SSE)",
			Extension: "sse.txt",
		},
		mediatype.TextPlain: {
			Label:     "Plain Text",
			Extension: "txt",
		},
		mediatype.URLEncoded: {
			Label:     "URL-encoded form",
			Extension: "urlencoded.txt",
		},
	}
)

type TypeMeta struct {
	Label     string
	Extension string
}

func Meta(langTag language.Tag, mediaType mediatype.Type) (TypeMeta, bool) {
	meta, ok := meta[mediaType]
	if !ok || langTag == language.English {
		return meta, ok
	}

	T := i18n.Func(langTag)

	switch mediaType {
	case mediatype.TextPlain:
		return TypeMeta{
			Label:     T(i18n.CommonTypeLabelPlainText),
			Extension: meta.Extension,
		}, ok
	case mediatype.MultipartForm:
		return TypeMeta{
			Label:     T(i18n.CommonTypeLabelMultipartForm),
			Extension: meta.Extension,
		}, ok
	case mediatype.URLEncoded:
		return TypeMeta{
			Label:     T(i18n.CommonTypeLabelURLEncodedForm),
			Extension: meta.Extension,
		}, ok
	default:
		return meta, ok
	}
}
