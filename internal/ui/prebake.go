package ui

import (
	"fmt"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

type Prebaked map[language.Tag][]byte

func (baseTemplates *BaseTemplates) Prebake(typ mediatype.Type, templates []string, data map[language.Tag]any) (Prebaked, error) {

	switch typ {
	case mediatype.HTML:
		return baseTemplates.prebakeHTML(templates, data)
	case mediatype.SchemaJSON:
		return prebakeTemplatesJSON(baseTemplates.schemaJSON, templates, data)
	case mediatype.OpenAPIJSON:
		return prebakeTemplatesJSON(baseTemplates.openApiJSON, templates, data)
	case mediatype.Markdown:
		return baseTemplates.prebakeMarkdown(templates, data)
	}
	return map[language.Tag][]byte{}, fmt.Errorf("prebaking for mediaType %s is not implemented", typ.String())
}
