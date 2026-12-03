package schema

import (
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"golang.org/x/text/language"
)

type schemaURI string

const (
	uri schemaURI = "https://json-schema.org/draft/2020-12/schema"
)

func NewRoot(path httpath.Path, required map[string]Schema) Root {
	return Root{
		SchemaURI: uri,
		ID:        path,
		Schema: Schema{
			Type:       Object,
			Required:   slices.Sorted(maps.Keys(required)),
			Properties: required,
		},
	}
}

func NewRootFrom(path httpath.Path, s Schema) Root {
	return Root{
		SchemaURI: uri,
		ID:        path,
		Schema:    s,
	}
}

type RootFunc func(langTag language.Tag) Root

type Root struct {
	SchemaURI schemaURI    `json:"$schema"`
	ID        httpath.Path `json:"$id"`
	Schema
}

func (root Root) WithTitle(title string) Root {
	root.Title = title
	return root
}

func (root Root) WithAdditionalProperties() Root {
	root.Schema.AdditionalProperties = new(true)
	return root
}

func (root Root) WithOptional(optional map[string]Schema) Root {
	if root.Properties == nil {
		root.Properties = make(map[string]Schema)
	}
	maps.Copy(root.Properties, optional)
	return root
}

func (root Root) WithOneOf(schemas ...Schema) Root {
	root.OneOf = append(root.OneOf, schemas...)
	return root
}

// AsMergePatch derives an RFC 7396 merge-patch schema from a resource schema:
// all fields become optional and readOnly properties are excluded.
func (root Root) AsMergePatch() Root {
	writable := make(map[string]Schema, len(root.Properties))
	for name, prop := range root.Properties {
		if !prop.ReadOnly {
			writable[name] = prop
		}
	}
	root.Required = nil
	root.Properties = writable
	if !root.ID.IsZero() {
		root.ID = root.ID.Join("merge-patch")
	}
	return root
}

func Ref(path httpath.Path) Schema {
	return Schema{Ref: path}
}

func New(types ...Type) Schema {
	s := Schema{}
	if slices.Contains(types, Object) {
		s.AdditionalProperties = new(false)
	}
	if len(types) == 1 {
		s.Type = types[0]
		return s
	}
	if len(types) > 1 {
		s.Type = types
	}
	return s
}

func From[T any](_ ...T) Schema {
	t := reflect.TypeFor[T]()

	switch t {
	case reflect.TypeFor[time.Time]():
		return Schema{Type: String, Format: FormatDateTime}
	case reflect.TypeFor[httpath.Path]():
		return Schema{Type: String, Format: FormatURIReference}
	}

	switch t.Kind() {
	case reflect.String:
		return Schema{Type: String}
	case reflect.Bool:
		return Schema{Type: Boolean}
	case reflect.Int32:
		return Schema{Type: Integer, Format: FormatInt32}
	case reflect.Int64:
		return Schema{Type: Integer, Format: FormatInt64}
	case reflect.Int, reflect.Int8, reflect.Int16,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return Schema{Type: Integer}
	case reflect.Float32:
		return Schema{Type: Number, Format: FormatFloat}
	case reflect.Float64:
		return Schema{Type: Number, Format: FormatDouble}
	case reflect.Slice, reflect.Array:
		return Schema{Type: Array}
	case reflect.Map, reflect.Struct:
		return Schema{Type: Object, AdditionalProperties: new(false)}
	default:
		return Schema{}
	}
}

type Schema struct {
	Ref              httpath.Path      `json:"$ref,omitzero"`
	Title            string            `json:"title,omitzero"`
	Description      string            `json:"description,omitzero"`
	Type             any               `json:"type,omitzero"`
	Const            any               `json:"const,omitzero"`
	Format           Format            `json:"format,omitzero"`
	ContentMediaType mediatypes.Type   `json:"contentMediaType,omitzero"`
	MinCodepoints    int               `json:"minLength,omitzero"`
	MaxCodepoints    int               `json:"maxLength,omitzero"`
	Minimum          *int64            `json:"minimum,omitzero"`
	Maximum          *int64            `json:"maximum,omitzero"`
	Pattern          string            `json:"pattern,omitzero"`
	ReadOnly         bool              `json:"readOnly,omitzero"`
	Enum             []any             `json:"enum,omitzero"`
	Examples         []any             `json:"examples,omitzero"`
	Required         []string          `json:"required,omitzero"`
	Properties       map[string]Schema `json:"properties,omitzero"`
	OneOf            []Schema          `json:"oneOf,omitzero"`
	Not              *Schema           `json:"not,omitzero"`
	Items            struct {
		Ref httpath.Path `json:"$ref"`
	} `json:"items,omitzero"`
	AdditionalProperties *bool `json:"additionalProperties,omitzero"`
	//all codes that are not directly mappable to json keywords
	XConstraints Constraints `json:"x-constraints,omitzero"`
}

func (s Schema) WithTypes(types ...Type) Schema {
	if len(types) == 0 {
		return s
	}

	var all []Type
	switch curr := s.Type.(type) {
	case Type:
		all = []Type{curr}
	case []Type:
		all = slices.Clone(curr)
	}

	for _, t := range types {
		if !slices.Contains(all, t) {
			all = append(all, t)
		}
	}

	if len(all) == 1 {
		s.Type = all[0]
	} else {
		s.Type = all
	}
	return s
}

func (s Schema) WithAdditionalProperties() Schema {
	s.AdditionalProperties = new(true)
	return s
}

func (schema Schema) WithMeta(title, description string) Schema {
	schema.Title = title
	return schema.WithDescription(description)
}

func (schema Schema) WithDescription(description string) Schema {
	schema.Description = description
	return schema
}

func (s Schema) WithEnum(values ...any) Schema {
	s.Enum = values
	return s
}

func (s Schema) WithConst(value any) Schema {
	s.Const = value
	return s
}

func (s Schema) WithExamples(examples ...any) Schema {
	s.Examples = examples
	return s
}

func (s Schema) WithMinimum(min int64) Schema {
	s.Minimum = &min
	return s
}

func (s Schema) WithMaximum(max int64) Schema {
	s.Maximum = &max
	return s
}

func (s Schema) WithFormat(format Format) Schema {
	s.Format = format
	return s
}

func (s Schema) WithProperties(properties map[string]Schema) Schema {
	if s.AdditionalProperties == nil {
		s.AdditionalProperties = new(false)
	}
	s.Properties = properties
	return s
}

func (s Schema) WithItemsRef(path httpath.Path) Schema {
	s.Items.Ref = path
	return s
}

func (s Schema) AsReadOnly() Schema {
	s.ReadOnly = true
	return s
}

func (s Schema) WithRef(path httpath.Path) Schema {
	s.Ref = path
	return s
}

func (s Schema) WithContentMediaType(typ mediatypes.Type) Schema {
	s.ContentMediaType = typ
	return s
}

func (s Schema) WithRequired(fields ...string) Schema {
	s.Required = append(s.Required, fields...)
	return s
}

func (s Schema) WithOneOf(schemas ...Schema) Schema {
	s.OneOf = append(s.OneOf, schemas...)
	return s
}

func (s Schema) WithNot(not Schema) Schema {
	s.Not = &not
	return s
}

type Constraints struct {
	MinBytes int64    `json:"minBytes,omitzero"`
	MaxBytes int64    `json:"maxBytes,omitzero"`
	MinWords int64    `json:"minWords,omitzero"`
	MaxWords int64    `json:"maxWords,omitzero"`
	Encoding string   `json:"encoding,omitzero"`
	Rules    []string `json:"rules,omitzero"`
}

func RequiredOneOff(langTag language.Tag, name string, schemas []Schema) string {
	nameContained := false
	var oneOffs [][]string
	for _, schema := range schemas {
		if !nameContained && slices.Contains(schema.Required, name) {
			nameContained = true
		}
		oneOffs = append(oneOffs, schema.Required)
	}
	if !nameContained {
		return i18n.Translate(langTag, i18n.CommonNo)
	}
	var b strings.Builder
	for i, oneOff := range oneOffs {
		if i > 0 {
			b.WriteByte('/')
		}
		if len(oneOff) == 1 {
			b.WriteString(oneOff[0])
		} else {
			b.WriteByte('(')
			b.WriteString(strings.Join(oneOff, ","))
			b.WriteByte(')')
		}
	}
	return b.String()
}
