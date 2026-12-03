package meta

import (
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/weblinking"
	"testing"

	"golang.org/x/text/language"
)

func constText(s string) i18n.TranslateFuncNoArgs {
	return func(language.Tag) string {
		return s
	}
}

func testGetHTML() Get {
	return Get{
		Responses: Responses{{Type: mediatypes.HTML}},
	}
}

func testGetJSON() Get {
	return Get{
		Responses: Responses{{Type: mediatypes.JSON}},
	}
}

func TestNewMetaPath_PatternValidation(t *testing.T) {
	t.Run("accepts valid static Path", func(t *testing.T) {
		p := httpath.MustPath("/custom")
		mp, err := NewMetaPath(
			p,
			nil,
			constText("Custom"),
			constText("Custom desc"),
			testGetHTML(),
			nil,
			MetaPathConfig{},
		)
		if err != nil {
			t.Fatalf("NewMetaPath returned unexpected error: %v", err)
		}
		if mp.Pattern() != p {
			t.Fatalf("mp.Pattern() = %v, want %v", mp.Pattern(), p)
		}
	})

	t.Run("rejects nil pattern", func(t *testing.T) {
		_, err := NewMetaPath(nil, nil, constText("Nil"), constText("Nil desc"), testGetHTML(), nil, MetaPathConfig{})
		if err == nil {
			t.Fatal("NewMetaPath(nil, ...) expected error, got nil")
		}
	})

	t.Run("rejects zero Path", func(t *testing.T) {
		_, err := NewMetaPath(
			httpath.Path{},
			nil,
			constText("Zero"),
			constText("Zero desc"),
			testGetHTML(),
			nil,
			MetaPathConfig{},
		)
		if err == nil {
			t.Fatal("NewMetaPath(Path{}, ...) expected error, got nil")
		}
	})

	t.Run("rejects zero PathTemplate", func(t *testing.T) {
		_, err := NewMetaPath(
			httpath.PathTemplate{},
			nil,
			constText("ZeroTemplate"),
			constText("ZeroTemplate desc"),
			testGetHTML(),
			nil,
			MetaPathConfig{},
		)
		if err == nil {
			t.Fatal("NewMetaPath(PathTemplate{}, ...) expected error, got nil")
		}
	})
}

func TestMeta_StaticPattern(t *testing.T) {
	rootPat := httpath.MustPath("/")
	parentPat := httpath.MustPath("/parent")
	childPat := httpath.MustPath("/parent/child")
	relatedPat := httpath.MustPath("/related")

	m := make(Meta)
	addPath := func(pat httpath.Pattern, title string, get Get, links Links) {
		t.Helper()
		mp, err := NewMetaPath(pat, nil, constText(title), constText(title+" desc"), get, links, MetaPathConfig{})
		if err != nil {
			t.Fatalf("NewMetaPath(%s) failed: %v", pat, err)
		}
		m, err = m.Add(*mp)
		if err != nil {
			t.Fatalf("m.Add(%s) failed: %v", pat, err)
		}
	}

	addPath(rootPat, "Home", testGetHTML(), nil)
	addPath(relatedPat, "Related", testGetJSON(), nil)
	addPath(parentPat, "Parent", testGetJSON(), Links{
		NewMetaLink(weblinking.Up, rootPat, constText("Home")),
	})
	addPath(childPat, "Child", testGetHTML(), Links{
		NewMetaLink(weblinking.Up, parentPat, constText("Parent")),
		NewMetaLink(weblinking.Related, relatedPat, constText("Related")),
	})

	t.Run("Path and Links work without WithParams", func(t *testing.T) {
		rg := m.MustGet(childPat, language.English)
		if got := rg.Path().String(); got != "/parent/child" {
			t.Fatalf("rg.Path() = %q, want %q", got, "/parent/child")
		}

		links := rg.Links(nil)

		selfLink, ok := links.First(weblinking.Self)
		if !ok {
			t.Fatal("expected rel=self link")
		}
		if selfLink.Target() != "/parent/child" || selfLink.Title != "Child" {
			t.Errorf("self link = %+v, want target /parent/child and title Child", selfLink)
		}

		if alts := links.Filter(weblinking.Alternate); len(alts) == 0 {
			t.Error("expected rel=alternate links for 0-param custom pattern")
		}

		relLink, ok := links.First(weblinking.Related)
		if !ok {
			t.Fatal("expected rel=related link")
		}
		if relLink.Target() != "/related" || relLink.Title != "Related" || relLink.Type != mediatypes.JSON {
			t.Errorf("related link = %+v, want target=/related title=Related type=%s", relLink, mediatypes.JSON)
		}
	})

	t.Run("Escape looks up custom 0-param target in Meta", func(t *testing.T) {
		esc := m.MustGet(childPat, language.English).Escape()
		if esc.Rel() != weblinking.Up || esc.Target() != "/parent" || esc.Title != "Parent" || esc.Type != mediatypes.JSON {
			t.Errorf("Escape() = %+v, want rel=up target=/parent title=Parent type=%s", esc, mediatypes.JSON)
		}
	})

	t.Run("Ancestors chains custom 0-param patterns and stops at custom root", func(t *testing.T) {
		if got := m.MustGet(rootPat, language.English).Ancestors(); got != nil {
			t.Fatalf("root Ancestors() = %#v, want nil", got)
		}

		anc := m.MustGet(childPat, language.English).Ancestors()
		if len(anc) != 2 {
			t.Fatalf("len(Ancestors) = %d, want 2: %#v", len(anc), anc)
		}
		if anc[0].Target() != "/" || anc[0].Title != "Home" || anc[0].Context == nil || anc[0].Context.String() != "/parent" {
			t.Errorf("anc[0] = %+v, want target=/ title=Home context=/parent", anc[0])
		}
		if anc[1].Target() != "/parent" || anc[1].Title != "Parent" || anc[1].Type != mediatypes.JSON || anc[1].Context != nil {
			t.Errorf("anc[1] = %+v, want target=/parent title=Parent type=%s context=nil", anc[1], mediatypes.JSON)
		}
	})
}
