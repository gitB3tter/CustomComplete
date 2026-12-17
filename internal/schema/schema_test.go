package schema

import (
	"encoding/json"
	"testing"

	"github.com/gitB3tter/httpkit/routepath"
)

func TestIsUnconstrainedString(t *testing.T) {
	tests := []struct {
		name   string
		schema Schema
		want   bool
	}{
		{
			name:   "plain string",
			schema: New(String),
			want:   true,
		},
		{
			name: "string with annotations",
			schema: New(String).
				WithMeta("Title", "Description").
				WithDefault("default").
				WithExamples("example").
				AsReadOnly(),
			want: true,
		},
		{
			name:   "uri-reference string",
			schema: From(routepath.Path{}),
			want:   false,
		},
		{
			name:   "integer",
			schema: New(Integer),
			want:   false,
		},
		{
			name: "string with minLength",
			schema: func() Schema {
				s := New(String)
				s.MinCodepoints = 1
				return s
			}(),
			want: false,
		},
		{
			name: "string with pattern",
			schema: func() Schema {
				s := New(String)
				s.Pattern = "^[a-z]+$"
				return s
			}(),
			want: false,
		},
		{
			name:   "string with enum",
			schema: New(String).WithEnum("a", "b"),
			want:   false,
		},
		{
			name:   "string with const",
			schema: New(String).WithConst("a"),
			want:   false,
		},
		{
			name:   "union types",
			schema: New(String, Integer),
			want:   false,
		},
		{
			name:   "ref",
			schema: Ref(routepath.MustPath("/docs/schemas/texts/item")),
			want:   false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.schema.IsUnconstrainedString(); got != tc.want {
				t.Errorf("IsUnconstrainedString() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSchemaItems(t *testing.T) {
	t.Run("WithItems marshals inline item schema", func(t *testing.T) {
		s := New(Array).WithItems(New(String).WithEnum("return=minimal", "handling=lenient"))
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		const want = `{"type":"array","items":{"type":"string","enum":["return=minimal","handling=lenient"]}}`
		if string(b) != want {
			t.Errorf("got %s, want %s", b, want)
		}
	})

	t.Run("WithItemsRef marshals $ref and rewrites via RewriteRefs", func(t *testing.T) {
		refPath := routepath.MustPath("/docs/schemas/texts/item")
		s := New(Array).WithItemsRef(refPath)
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		const wantBefore = `{"type":"array","items":{"$ref":"/docs/schemas/texts/item"}}`
		if string(b) != wantBefore {
			t.Errorf("got %s, want %s", b, wantBefore)
		}

		rewritten := s.RewriteRefs(func(p routepath.Path) string {
			return "#/components/schemas/" + p.String()
		})
		b2, err := json.Marshal(rewritten)
		if err != nil {
			t.Fatalf("json.Marshal(rewritten): %v", err)
		}
		const wantAfter = `{"type":"array","items":{"$ref":"#/components/schemas//docs/schemas/texts/item"}}`
		if string(b2) != wantAfter {
			t.Errorf("rewritten = %s, want %s", b2, wantAfter)
		}
	})
}
