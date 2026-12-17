package httpath

import (
	"errors"
	"slices"
	"testing"
)

func TestPathParams(t *testing.T) {
	tests := []struct {
		path Pattern
		want []PathParam
	}{
		{path: MustPath("/"), want: nil},
		{path: MustPath("/texts"), want: nil},
		{path: MustPathTemplate("/texts/{textID}"), want: []PathParam{"textID"}},
		{path: MustPathTemplate("/texts/{textID}/file"), want: []PathParam{"textID"}},
		{path: MustPathTemplate("/a/{first}/b/{second}"), want: []PathParam{"first", "second"}},
	}

	for _, tc := range tests {
		got := tc.path.Params()
		if !slices.Equal(got, tc.want) {
			t.Errorf("Path(%q).Params() = %#v, want %#v", tc.path, got, tc.want)
		}
	}
}

func TestPathJoinParam(t *testing.T) {
	if got := MustPath("/texts").JoinParam("textID"); got.raw != "/texts/{textID}" {
		t.Errorf("got %q, want %q", got, "/texts/{textID}")
	}
	if got := MustPath("/texts").JoinParam("textID").Join("file"); got.raw != "/texts/{textID}/file" {
		t.Errorf("got %q, want %q", got, "/texts/{textID}/file")
	}
}

func TestParsePathTemplateRejectsAnchor(t *testing.T) {
	for _, s := range []string{"/{$}", "/texts/{$}"} {
		if _, err := ParsePathTemplate(s); err == nil {
			t.Errorf("ParsePathTemplate(%q) succeeded, want error", s)
		}
	}
	if _, err := ParsePath("/{$}"); err == nil {
		t.Errorf(`ParsePath("/{$}") succeeded, want error`)
	}
}

func TestLiteralSegmentValidation(t *testing.T) {
	badSegments := []string{
		"",
		".",
		"..",
		"a/b",
		"a//b",
		"/a",
		"{x}",
		"a{b",
		"a}b",
		"a?b",
		"a#b",
		"a\x00b",
		"a\x7fb",
		"\xff",
	}

	basePath := MustPath("/texts")
	baseTmpl := MustPathTemplate("/texts/{id}")

	mustPanic := func(t *testing.T, name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s did not panic", name)
			}
		}()
		fn()
	}

	for _, seg := range badSegments {
		mustPanic(t, "Path.Join("+seg+")", func() {
			basePath.Join(seg)
		})
		mustPanic(t, "PathTemplate.Join("+seg+")", func() {
			baseTmpl.Join(seg)
		})

		_, err := baseTmpl.Expand(map[PathParam]string{"id": seg})
		expandErr, ok := errors.AsType[*ExpandError](err)
		if !ok {
			t.Errorf("Expand(id=%q) error = %T (%v), want *ExpandError", seg, err, err)
			continue
		}
		if !slices.Equal(expandErr.Invalid, []PathParam{"id"}) {
			t.Errorf("Expand(id=%q).Invalid = %v, want [id]", seg, expandErr.Invalid)
		}
	}

	badParsePaths := []string{
		"",
		"texts",
		"/texts/",
		"/.",
		"/..",
		"/a/./b",
		"/a//b",
		"//a",
		"/{x}",
		"/a{b",
		"/a}b",
		"/a?b",
		"/a#b",
		"/a\x00b",
		"/a\x7fb",
		"/\xff",
	}
	for _, p := range badParsePaths {
		if _, err := ParsePath(p); err == nil {
			t.Errorf("ParsePath(%q) succeeded, want error", p)
		}
	}

	badParseTemplates := []string{
		"",
		"texts/{id}",
		"/texts/{id}/",
		"/./{id}",
		"/../{id}",
		"/a/./b/{id}",
		"/a//b/{id}",
		"//a/{id}",
		"/a{b/{id}",
		"/a}b/{id}",
		"/a?b/{id}",
		"/a#b/{id}",
		"/a\x00b/{id}",
		"/a\x7fb/{id}",
		"/\xff/{id}",
	}
	for _, tmpl := range badParseTemplates {
		if _, err := ParsePathTemplate(tmpl); err == nil {
			t.Errorf("ParsePathTemplate(%q) succeeded, want error", tmpl)
		}
	}

	// Valid cases.
	if got := MustPath("/").Join("texts", "new").String(); got != "/texts/new" {
		t.Errorf(`MustPath("/").Join("texts", "new") = %q, want "/texts/new"`, got)
	}
	if got := baseTmpl.Join("edit").String(); got != "/texts/{id}/edit" {
		t.Errorf(`baseTmpl.Join("edit") = %q, want "/texts/{id}/edit"`, got)
	}
	if p, err := baseTmpl.Expand(map[PathParam]string{"id": "42"}); err != nil || p.String() != "/texts/42" {
		t.Errorf(`baseTmpl.Expand(42) = (%q, %v), want ("/texts/42", nil)`, p, err)
	}
}

func TestMatch(t *testing.T) {
	t.Run("Path.Match", func(t *testing.T) {
		p := MustPath("/texts")
		if params, ok := p.Match("/texts"); !ok || len(params) != 0 {
			t.Errorf(`p.Match("/texts") = (%v, %v), want (nil/empty, true)`, params, ok)
		}
		if _, ok := p.Match("/other"); ok {
			t.Errorf(`p.Match("/other") = true, want false`)
		}
		if _, ok := p.Match("/texts/123"); ok {
			t.Errorf(`p.Match("/texts/123") = true, want false`)
		}
		if _, ok := (Path{}).Match(""); ok {
			t.Errorf(`zero Path.Match("") = true, want false`)
		}
		if _, ok := (Path{}).Match("/texts"); ok {
			t.Errorf(`zero Path.Match("/texts") = true, want false`)
		}
	})

	t.Run("PathTemplate.Match", func(t *testing.T) {
		tmpl := MustPathTemplate("/texts/{textID}")
		params, ok := tmpl.Match("/texts/123")
		if !ok || params["textID"] != "123" || len(params) != 1 {
			t.Errorf(`tmpl.Match("/texts/123") = (%v, %v), want (map[textID:123], true)`, params, ok)
		}

		for _, bad := range []string{"/other/123", "/texts", "/texts/123/file", "texts/123", "", "/texts/"} {
			if gotParams, ok := tmpl.Match(bad); ok {
				t.Errorf("tmpl.Match(%q) = (%v, true), want false", bad, gotParams)
			}
		}

		multi := MustPathTemplate("/a/{x}/b/{y}")
		params, ok = multi.Match("/a/hello/b/world")
		if !ok || params["x"] != "hello" || params["y"] != "world" || len(params) != 2 {
			t.Errorf(`multi.Match("/a/hello/b/world") = (%v, %v), want (x:hello, y:world, true)`, params, ok)
		}
		if _, ok := multi.Match("/a/hello/c/world"); ok {
			t.Errorf(`multi.Match("/a/hello/c/world") = true, want false`)
		}

		if _, ok := (PathTemplate{}).Match("/texts/123"); ok {
			t.Errorf(`zero PathTemplate.Match("/texts/123") = true, want false`)
		}
	})
}
