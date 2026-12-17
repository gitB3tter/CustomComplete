package schema

import (
	"customcomplete/internal/i18n"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

type schemaURI string

const (
	uri schemaURI = "https://json-schema.org/draft/2020-12/schema"
)

func NewRoot(path routepath.Path, required map[string]Schema) Root {
	if path.IsZero() {
		panic("schema: root $id path is zero")
	}
	return Root{
		SchemaURI: uri,
		ID:        path,
		Schema: Schema{
			Type:                 Object,
			Required:             slices.Sorted(maps.Keys(required)),
			Properties:           required,
			AdditionalProperties: new(false),
		},
	}
}

func NewRootFrom(path routepath.Path, s Schema) Root {
	if path.IsZero() {
		panic("schema: root $id path is zero")
	}
	return Root{
		SchemaURI: uri,
		ID:        path,
		Schema:    s,
	}
}

type RootFunc func(langTag language.Tag) Root

type Root struct {
	SchemaURI schemaURI      `json:"$schema"`
	ID        routepath.Path `json:"$id"`
	Schema
}

func (root Root) WithTitle(title string) Root {
	root.Title = title
	return root
}

func (root Root) WithMeta(title, description string) Root {
	root.Schema = root.Schema.WithMeta(title, description)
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

func (root Root) WithNot(not Schema) Root {
	root.Not = &not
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
		root.ID = root.ID.MustJoin("merge-patch")
	}
	return root
}

type Reference struct {
	path routepath.Path
	ptr  string
}

func (r Reference) MarshalText() ([]byte, error) {
	if r.ptr != "" {
		return []byte(r.ptr), nil
	}
	return r.path.MarshalText()
}

func (s Schema) RewriteRefs(fn func(routepath.Path) string) Schema {
	if !s.Ref.path.IsZero() {
		s.Ref = Reference{ptr: fn(s.Ref.path)}
	}
	if s.Items != nil {
		items := s.Items.RewriteRefs(fn)
		s.Items = &items
	}
	if len(s.Properties) > 0 {
		props := make(map[string]Schema, len(s.Properties))
		for k, v := range s.Properties {
			props[k] = v.RewriteRefs(fn)
		}
		s.Properties = props
	}
	if len(s.OneOf) > 0 {
		oneOf := make([]Schema, len(s.OneOf))
		for i, v := range s.OneOf {
			oneOf[i] = v.RewriteRefs(fn)
		}
		s.OneOf = oneOf
	}
	if s.Not != nil {
		not := s.Not.RewriteRefs(fn)
		s.Not = &not
	}
	return s
}

func Ref(path routepath.Path) Schema {
	return Schema{Ref: Reference{path: path}}
}

func RefPtr(ptr string) Schema {
	return Schema{Ref: Reference{ptr: ptr}}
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
	case reflect.TypeFor[routepath.Path]():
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
	Ref                  Reference         `json:"$ref,omitzero"`
	Title                string            `json:"title,omitzero"`
	Description          string            `json:"description,omitzero"`
	Type                 any               `json:"type,omitzero"`
	Const                any               `json:"const,omitzero"`
	Format               Format            `json:"format,omitzero"`
	ContentMediaType     mediatype.Type    `json:"contentMediaType,omitzero"`
	MinCodepoints        int               `json:"minLength,omitzero"`
	MaxCodepoints        int               `json:"maxLength,omitzero"`
	Minimum              *int64            `json:"minimum,omitzero"`
	Maximum              *int64            `json:"maximum,omitzero"`
	Pattern              string            `json:"pattern,omitzero"`
	ReadOnly             bool              `json:"readOnly,omitzero"`
	Enum                 []any             `json:"enum,omitzero"`
	Default              any               `json:"default,omitzero"`
	Examples             []any             `json:"examples,omitzero"`
	Required             []string          `json:"required,omitzero"`
	Properties           map[string]Schema `json:"properties,omitzero"`
	OneOf                []Schema          `json:"oneOf,omitzero"`
	Not                  *Schema           `json:"not,omitzero"`
	Items                *Schema           `json:"items,omitzero"`
	AdditionalProperties *bool             `json:"additionalProperties,omitzero"`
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

func (s Schema) WithDefault(value any) Schema {
	s.Default = value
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

func (s Schema) WithItems(item Schema) Schema {
	s.Items = &item
	return s
}

func (s Schema) WithItemsRef(path routepath.Path) Schema {
	s.Items = &Schema{Ref: Reference{path: path}}
	return s
}

func (s Schema) AsReadOnly() Schema {
	s.ReadOnly = true
	return s
}

func (s Schema) WithRef(path routepath.Path) Schema {
	s.Ref = Reference{path: path}
	return s
}

func (s Schema) WithContentMediaType(typ mediatype.Type) Schema {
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

// IsUnconstrainedString reports whether s accepts any arbitrary string value
// without type conversion or validation constraints.
func (s Schema) IsUnconstrainedString() bool {
	s.Title = ""
	s.Description = ""
	s.Default = nil
	s.Examples = nil
	s.ReadOnly = false
	return reflect.DeepEqual(s, Schema{Type: String})
}

type Constraints struct {
	MinBytes int64  `json:"minBytes,omitzero"`
	MaxBytes int64  `json:"maxBytes,omitzero"`
	MinWords int64  `json:"minWords,omitzero"`
	MaxWords int64  `json:"maxWords,omitzero"`
	Encoding string `json:"encoding,omitzero"`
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
