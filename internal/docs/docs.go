package docs

import (
	"customcomplete/internal/cache"
	"customcomplete/internal/constraints"
	"customcomplete/internal/i18n"
	"customcomplete/internal/schema"
	"customcomplete/internal/ui"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/prefer"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

func docsTitle(langTag language.Tag, title string) string {
	return i18n.Translate(langTag, i18n.NavigationDocumentation) + ": " + title
}

type attachment struct {
	Path        routepath.Path
	Filename    constraints.SafeFilename
	FileSizeFmt string
	Type        mediatype.Type
	TypeMeta    schema.TypeMeta
}

type collection struct {
	Base  ui.BaseDataHTML
	Items weblinking.Links
}

type linkrels struct {
	Context string
	Links   []linkrel
}

type linkrel struct {
	Rel         weblinking.Rel
	RelLink     string
	Title       string
	TargetDoc   routepath.Path
	Description string
}

func extensionRelLink(rel weblinking.Rel) string {
	s := string(rel)
	if strings.HasPrefix(s, "/") {
		return s
	}
	if u, err := url.Parse(s); err == nil && (u.Scheme == "http" || u.Scheme == "https") {
		if strings.HasPrefix(u.Path, "/docs/") {
			return u.Path
		}
		return s
	}
	return ""
}

type responseRow struct {
	Type         mediatype.Type
	Label        string
	CacheControl cache.Control
	Schema       *attachment
}

type responseTable struct {
	Context string
	Rows    []responseRow
}

type request struct {
	ContentType mediatype.Type
	Label       string
	Schema      *attachment
	Fields      []field
}

type operationDoc struct {
	Method            string
	ContentTypes      mediatype.Types
	MaxContentSizeFmt string
	Preferences       prefer.Preferences
	Requests          []request
	RedirectTitle     string
	RedirectDoc       routepath.Path
}

type field struct {
	Name        string
	Required    string
	Type        string
	Constraints []string
	Description string
}

func formatFields(langTag language.Tag, root schema.Root) []field {
	T := i18n.Func(langTag)

	order := make([]string, 0, len(root.Properties))
	addName := func(name string) {
		if _, ok := root.Properties[name]; ok && !slices.Contains(order, name) {
			order = append(order, name)
		}
	}
	for _, name := range root.Required {
		addName(name)
	}
	for _, branch := range root.OneOf {
		for _, name := range branch.Required {
			addName(name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(root.Properties)) {
		addName(name)
	}

	fields := make([]field, 0, len(order))
	for _, name := range order {
		prop := root.Properties[name]

		var required string
		switch {
		case slices.Contains(root.Required, name):
			required = T(i18n.CommonYes)
		case len(root.OneOf) > 0:
			required = schema.RequiredOneOff(langTag, name, root.OneOf)
		default:
			required = T(i18n.CommonNo)
		}

		var typ string
		if !prop.ContentMediaType.IsZero() {
			typ = prop.ContentMediaType.Essence()
		} else {
			typ = formatSchemaType(prop.Type)
		}

		fields = append(fields, field{
			Name:        name,
			Required:    required,
			Type:        typ,
			Constraints: formatConstraints(langTag, prop),
			Description: prop.Description,
		})
	}
	return fields
}

func formatConstraints(langTag language.Tag, s schema.Schema) []string {
	var out []string
	T := i18n.Func(langTag)
	printer := message.NewPrinter(langTag)

	isNotBlank := s.Pattern == constraints.NotBlankPattern
	isSha256Hex := s.Pattern == constraints.Sha256HexPattern &&
		s.MinCodepoints == constraints.Sha256HexLength &&
		s.MaxCodepoints == constraints.Sha256HexLength
	isSafeFilename := s.Pattern == constraints.SafeFilenamePattern

	if isNotBlank {
		out = append(out, T(i18n.DocsConstraintsNotBlank))
	}
	if isSha256Hex {
		out = append(out, T(i18n.DocsConstraintsSha256Hex))
	}
	if isSafeFilename {
		out = append(out, T(i18n.DocsConstraintsSafeFilename))
	}

	if !isSha256Hex {
		if s.MinCodepoints > 0 && !(isNotBlank && s.MinCodepoints == 1) {
			out = append(out, T(i18n.DocsConstraintsMinCodePoints, s.MinCodepoints))
		}
		if s.MaxCodepoints > 0 {
			out = append(out, T(i18n.DocsConstraintsMaxCodePoints, s.MaxCodepoints))
		}
	}

	if s.Pattern != "" && !isSha256Hex && !isSafeFilename && !isNotBlank {
		out = append(out, T(i18n.DocsConstraintsPattern, s.Pattern))
	}
	if s.Format != "" {
		out = append(out, T(i18n.DocsConstraintsFormat, string(s.Format)))
	}
	if s.Default != nil {
		out = append(out, T(i18n.DocsConstraintsDefault, printer.Sprintf("%v", s.Default)))
	}

	if s.Minimum != nil {
		out = append(out, T(i18n.DocsConstraintsMinimum, *s.Minimum))
	}
	if s.Maximum != nil {
		out = append(out, T(i18n.DocsConstraintsMaximum, *s.Maximum))
	}

	if s.XConstraints.Encoding != "" {
		out = append(out, T(i18n.DocsConstraintsEncoding, strings.ToUpper(s.XConstraints.Encoding)))
	}
	if s.XConstraints.MinBytes > 0 {
		out = append(out, T(i18n.DocsConstraintsMinBytes, i18n.FormatBytesLocale(s.XConstraints.MinBytes, langTag)))
	}
	if s.XConstraints.MaxBytes > 0 {
		out = append(out, T(i18n.DocsConstraintsMaxBytes, i18n.FormatBytesLocale(s.XConstraints.MaxBytes, langTag)))
	}
	if s.XConstraints.MinWords > 0 {
		out = append(out, T(i18n.DocsConstraintsMinWords, printer.Sprintf("%d", s.XConstraints.MinWords)))
	}
	if s.XConstraints.MaxWords > 0 {
		out = append(out, T(i18n.DocsConstraintsMaxWords, printer.Sprintf("%d", s.XConstraints.MaxWords)))
	}

	return out
}

func formatSchemaType(typ any) string {
	switch t := typ.(type) {
	case schema.Type:
		return string(t)
	case []schema.Type:
		parts := make([]string, 0, len(t))
		for _, item := range t {
			parts = append(parts, string(item))
		}
		return strings.Join(parts, " | ")
	default:
		return ""
	}
}
