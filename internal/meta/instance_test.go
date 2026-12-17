package meta

import (
	"customcomplete/internal/cache"
	"customcomplete/internal/errs"
	"customcomplete/internal/i18n"
	"customcomplete/internal/schema"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/prefer"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

func constText(s string) i18n.TranslateFuncNoArgs {
	return func(language.Tag) string {
		return s
	}
}

func testGetHTML() Get {
	return Get{
		Responses: Responses{{Type: mediatype.HTML}},
	}
}

func testGetJSON() Get {
	return Get{
		Responses: Responses{{Type: mediatype.JSON}},
	}
}

func TestNewResource_PatternValidation(t *testing.T) {
	validDoc := ResourceConfig{DocPath: routepath.MustPath("/docs/custom")}

	t.Run("accepts valid static Path", func(t *testing.T) {
		p := routepath.MustPath("/custom")
		mp, err := NewResource(
			p,
			nil,
			constText("Custom"),
			constText("Custom desc"),
			testGetHTML(),
			nil,
			validDoc,
		)
		if err != nil {
			t.Fatalf("NewResource returned unexpected error: %v", err)
		}
		if mp.Pattern() != p {
			t.Fatalf("mp.Pattern() = %v, want %v", mp.Pattern(), p)
		}
	})

	t.Run("rejects nil pattern", func(t *testing.T) {
		_, err := NewResource(nil, nil, constText("Nil"), constText("Nil desc"), testGetHTML(), nil, validDoc)
		if err == nil {
			t.Fatal("NewResource(nil, ...) expected error, got nil")
		}
	})

	t.Run("rejects zero Path", func(t *testing.T) {
		_, err := NewResource(
			routepath.Path{},
			nil,
			constText("Zero"),
			constText("Zero desc"),
			testGetHTML(),
			nil,
			validDoc,
		)
		if err == nil {
			t.Fatal("NewResource(Path{}, ...) expected error, got nil")
		}
	})

	t.Run("rejects zero PathTemplate", func(t *testing.T) {
		_, err := NewResource(
			routepath.Template{},
			nil,
			constText("ZeroTemplate"),
			constText("ZeroTemplate desc"),
			testGetHTML(),
			nil,
			validDoc,
		)
		if err == nil {
			t.Fatal("NewResource(PathTemplate{}, ...) expected error, got nil")
		}
	})

	t.Run("rejects zero DocPath", func(t *testing.T) {
		_, err := NewResource(
			routepath.MustPath("/custom"),
			nil,
			constText("Custom"),
			constText("Custom desc"),
			testGetHTML(),
			nil,
			ResourceConfig{},
		)
		if err == nil {
			t.Fatal("NewResource with zero DocPath expected error, got nil")
		}
	})

	t.Run("requires non-empty ModifiedSuccess and Delete.Success for mutating resources", func(t *testing.T) {
		pat := routepath.MustPath("/custom")
		docCfg := func() ResourceConfig {
			return ResourceConfig{DocPath: routepath.MustPath("/docs/custom")}
		}
		validPost := &Post{Requests: map[mediatype.Type]schema.RootFunc{mediatype.URLEncoded: nil}, MaxContentSize: 1024}
		validPatch := &Patch{ContentTypes: mediatype.Types{mediatype.MergePatchJSON}, MaxContentSize: 1024}
		putGet := Get{Responses: Responses{{
			Type: mediatype.TextPlain,
			Schema: func(language.Tag) schema.Root {
				s := schema.New(schema.String)
				s.XConstraints.MaxBytes = 1024
				return schema.NewRootFrom(routepath.MustPath("/docs/schemas/custom"), s)
			},
		}}}
		bilingualEmptyDe := func(langTag language.Tag) string {
			if langTag == language.German {
				return ""
			}
			return "ok"
		}

		cases := []struct {
			name string
			get  Get
			cfg  func() ResourceConfig
		}{
			{
				name: "POST nil ModifiedSuccess",
				get:  testGetHTML(),
				cfg: func() ResourceConfig {
					c := docCfg()
					c.Post = validPost
					return c
				},
			},
			{
				name: "PATCH nil ModifiedSuccess",
				get:  testGetHTML(),
				cfg: func() ResourceConfig {
					c := docCfg()
					c.Patch = validPatch
					return c
				},
			},
			{
				name: "PUT nil ModifiedSuccess",
				get:  putGet,
				cfg: func() ResourceConfig {
					c := docCfg()
					c.Put = &Put{}
					return c
				},
			},
			{
				name: "POST empty ModifiedSuccess",
				get:  testGetHTML(),
				cfg: func() ResourceConfig {
					c := docCfg()
					c.Post = validPost
					c.ModifiedSuccess = bilingualEmptyDe
					return c
				},
			},
			{
				name: "DELETE nil Delete.Success",
				get:  testGetHTML(),
				cfg: func() ResourceConfig {
					c := docCfg()
					c.Delete = &Delete{Redirect: routepath.MustPath("/")}
					return c
				},
			},
			{
				name: "DELETE empty Delete.Success",
				get:  testGetHTML(),
				cfg: func() ResourceConfig {
					c := docCfg()
					c.Delete = &Delete{Redirect: routepath.MustPath("/")}
					c.Delete.Success = bilingualEmptyDe
					return c
				},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := NewResource(pat, nil, constText("Custom"), constText("Custom desc"), tc.get, nil, tc.cfg()); err == nil {
					t.Fatalf("expected error for %s, got nil", tc.name)
				}
			})
		}
	})

	t.Run("rejects 201 Created POST with nil or zero Resource", func(t *testing.T) {
		pat := routepath.MustPath("/items")
		for _, tc := range []struct {
			name string
			res  routepath.Pattern
		}{
			{name: "nil Resource", res: nil},
			{name: "zero Resource", res: routepath.Path{}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				cfg := ResourceConfig{
					DocPath:         routepath.MustPath("/docs/items"),
					ModifiedSuccess: constText("Item created"),
					Post: &Post{
						Requests:       map[mediatype.Type]schema.RootFunc{mediatype.URLEncoded: nil},
						MaxContentSize: 1024,
						SuccessStatus:  http.StatusCreated,
						Resource:       tc.res,
					},
				}
				if _, err := NewResource(pat, nil, constText("Items"), constText("Items desc"), testGetHTML(), nil, cfg); err == nil {
					t.Fatalf("expected error for 201 Created with %s, got nil", tc.name)
				}
			})
		}
	})

	t.Run("rejects zero content type in Post and Patch", func(t *testing.T) {
		pat := routepath.MustPath("/items")
		postCfg := ResourceConfig{
			DocPath:         routepath.MustPath("/docs/items"),
			ModifiedSuccess: constText("Items modified"),
			Post: &Post{
				Requests:       map[mediatype.Type]schema.RootFunc{{}: nil},
				MaxContentSize: 1024,
			},
		}
		if _, err := NewResource(pat, nil, constText("Items"), constText("Items desc"), testGetHTML(), nil, postCfg); err == nil {
			t.Fatal("expected error for zero content type in Post.Requests, got nil")
		}

		patchCfg := ResourceConfig{
			DocPath:         routepath.MustPath("/docs/items"),
			ModifiedSuccess: constText("Items modified"),
			Patch: &Patch{
				ContentTypes:   mediatype.Types{{}},
				MaxContentSize: 1024,
			},
		}
		if _, err := NewResource(pat, nil, constText("Items"), constText("Items desc"), testGetHTML(), nil, patchCfg); err == nil {
			t.Fatal("expected error for zero content type in Patch.ContentTypes, got nil")
		}
	})

	t.Run("rejects invalid Delete Redirect and Fallback", func(t *testing.T) {
		pat := routepath.MustPath("/items")
		cases := []struct {
			name string
			del  *Delete
		}{
			{
				name: "nil Redirect",
				del:  &Delete{Success: constText("Deleted")},
			},
			{
				name: "zero Path Redirect",
				del:  &Delete{Redirect: routepath.Path{}, Success: constText("Deleted")},
			},
			{
				name: "zero PathTemplate Redirect",
				del:  &Delete{Redirect: routepath.Template{}, Success: constText("Deleted")},
			},
			{
				name: "zero Fallback",
				del:  &Delete{Redirect: routepath.MustPath("/"), Fallback: routepath.Template{}, Success: constText("Deleted")},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				cfg := ResourceConfig{
					DocPath: routepath.MustPath("/docs/items"),
					Delete:  tc.del,
				}
				if _, err := NewResource(pat, nil, constText("Items"), constText("Items desc"), testGetHTML(), nil, cfg); err == nil {
					t.Fatalf("expected error for %s, got nil", tc.name)
				}
			})
		}
	})
}

func TestMeta_StaticPattern(t *testing.T) {
	rootPat := routepath.MustPath("/")
	parentPat := routepath.MustPath("/parent")
	childPat := routepath.MustPath("/parent/child")
	relatedPat := routepath.MustPath("/related")

	r := make(Resources)
	addPath := func(pat routepath.Pattern, title string, get Get, links Links) {
		t.Helper()
		mp, err := NewResource(pat, nil, constText(title), constText(title+" desc"), get, links, ResourceConfig{
			DocPath: routepath.MustPath("/docs").MustJoin(strings.ToLower(title)),
		})
		if err != nil {
			t.Fatalf("NewResource(%s) failed: %v", pat, err)
		}
		r, err = r.Add(*mp)
		if err != nil {
			t.Fatalf("r.Add(%s) failed: %v", pat, err)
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

	m := NewMeta(Config{RootPath: rootPat}, r)

	t.Run("Path and Links work for static patterns", func(t *testing.T) {
		rg := m.Must(childPat, language.English, nil)
		if got := rg.Path().String(); got != "/parent/child" {
			t.Fatalf("rg.Path() = %q, want %q", got, "/parent/child")
		}

		links := rg.Links(mediatype.Type{}, nil)

		selfLink, ok := links.First(weblinking.Self)
		if !ok {
			t.Fatal("expected rel=self link")
		}
		if selfLink.Target() != "/parent/child" || selfLink.Title() != "Child" {
			t.Errorf("self link = %+v, want target /parent/child and title Child", selfLink)
		}

		if alts := links.Filter(weblinking.Alternate); len(alts) == 0 {
			t.Error("expected rel=alternate links for 0-param custom pattern")
		}

		relLink, ok := links.First(weblinking.Related)
		if !ok {
			t.Fatal("expected rel=related link")
		}
		if relLink.Target() != "/related" || relLink.Title() != "Related" || relLink.Type() != mediatype.JSON {
			t.Errorf("related link = %+v, want target=/related title=Related type=%s", relLink, mediatype.JSON)
		}
	})

	t.Run("Escape looks up custom 0-param target in Meta", func(t *testing.T) {
		esc := m.Must(childPat, language.English, nil).Escape()
		if esc.Rel() != weblinking.Up || esc.Target() != "/parent" || esc.Title() != "Parent" || esc.Type() != mediatype.JSON {
			t.Errorf("Escape() = %+v, want rel=up target=/parent title=Parent type=%s", esc, mediatype.JSON)
		}
		escDirect := m.Escape(childPat, language.English)
		if escDirect != esc {
			t.Errorf("m.Escape(childPat) = %+v, want %+v", escDirect, esc)
		}
	})

	t.Run("Ancestors chains custom 0-param patterns and stops at custom root", func(t *testing.T) {
		if got := m.Must(rootPat, language.English, nil).Ancestors(); got != nil {
			t.Fatalf("root Ancestors() = %#v, want nil", got)
		}

		anc := m.Must(childPat, language.English, nil).Ancestors()
		if len(anc) != 2 {
			t.Fatalf("len(Ancestors) = %d, want 2: %#v", len(anc), anc)
		}
		if anc[0].Target() != "/" || anc[0].Title() != "Home" || anc[0].Context() == nil || anc[0].Context().String() != "/parent" {
			t.Errorf("anc[0] = %+v, want target=/ title=Home context=/parent", anc[0])
		}
		if anc[1].Target() != "/parent" || anc[1].Title() != "Parent" || anc[1].Type() != mediatype.JSON || anc[1].Context() != nil {
			t.Errorf("anc[1] = %+v, want target=/parent title=Parent type=%s context=nil", anc[1], mediatype.JSON)
		}
	})
}

func TestMeta_SelfQueryParamLink(t *testing.T) {
	itemPat := routepath.MustTemplate("/texts/{textID}")
	searchPat := routepath.MustPath("/suggestions")
	alwaysPat := routepath.MustPath("/audit")

	itemRes, err := NewResource(
		itemPat,
		map[routepath.Param]schema.Schema{routepath.MustParam("textID"): schema.New(schema.String)},
		constText("Text"),
		constText("Text desc"),
		testGetHTML(),
		Links{
			NewMetaLink(weblinking.Search, searchPat, constText("Search")).WithSelfAsQuery("source").Conditional(),
			NewMetaLink(weblinking.Related, alwaysPat, constText("Audit")).WithSelfAsQuery("target"),
		},
		ResourceConfig{DocPath: routepath.MustPath("/docs/texts/item")},
	)
	if err != nil {
		t.Fatalf("NewResource(item): %v", err)
	}

	searchRes, err := NewResource(
		searchPat,
		nil,
		constText("Suggestions"),
		constText("Suggestions desc"),
		Get{
			Responses: Responses{{Type: mediatype.HTML}},
			QueryParams: []QueryParam{
				{Name: "source", Schema: schema.From(routepath.Path{}), Description: constText("Source"), Accepts: []routepath.Pattern{itemPat}},
			},
		},
		nil,
		ResourceConfig{DocPath: routepath.MustPath("/docs/suggestions")},
	)
	if err != nil {
		t.Fatalf("NewResource(search): %v", err)
	}

	auditRes, err := NewResource(
		alwaysPat,
		nil,
		constText("Audit"),
		constText("Audit desc"),
		Get{
			Responses: Responses{{Type: mediatype.HTML}},
			QueryParams: []QueryParam{
				{Name: "target", Schema: schema.From(routepath.Path{}), Description: constText("Target")},
			},
		},
		nil,
		ResourceConfig{DocPath: routepath.MustPath("/docs/audit")},
	)
	if err != nil {
		t.Fatalf("NewResource(audit): %v", err)
	}

	m := NewMeta(Config{}, Resources{itemPat: itemRes, searchPat: searchRes, alwaysPat: auditRes})
	rg := m.Must(itemPat, language.English, map[routepath.Param]string{routepath.MustParam("textID"): "42"})

	t.Run("omits conditional self-query link when expand is nil, keeps non-conditional", func(t *testing.T) {
		links := rg.Links(mediatype.Type{}, nil)
		if _, hasSearch := links.First(weblinking.Search); hasSearch {
			t.Errorf("expected conditional rel=search to be omitted when expand is nil")
		}
		auditLink, ok := links.First(weblinking.Related)
		if !ok {
			t.Fatalf("expected non-conditional rel=related link")
		}
		if auditLink.Target() != "/audit?target=%2Ftexts%2F42" || auditLink.Title() != "Audit" {
			t.Errorf("auditLink = %+v, want target=/audit?target=%%2Ftexts%%2F42 title=Audit", auditLink)
		}
	})

	t.Run("emits conditional self-query link with custom title when opted in via expand", func(t *testing.T) {
		links := rg.Links(mediatype.Type{}, map[routepath.Pattern][]LinkExpand{
			searchPat: {{Title: `Suggestions for "Hamlet"`}},
		})
		searchLink, ok := links.First(weblinking.Search)
		if !ok {
			t.Fatalf("expected rel=search link when opted in via expand")
		}
		if searchLink.Target() != "/suggestions?source=%2Ftexts%2F42" || searchLink.Title() != `Suggestions for "Hamlet"` {
			t.Errorf("searchLink = %+v, want target=/suggestions?source=%%2Ftexts%%2F42 title=Suggestions for \"Hamlet\"", searchLink)
		}
	})
}

func TestInstance_ModifiedSuccessAndDeleteSuccess(t *testing.T) {
	itemPat := routepath.MustPath("/item")
	filePat := routepath.MustPath("/item/file")

	localized := func(prefix string) i18n.TranslateFuncNoArgs {
		return func(langTag language.Tag) string {
			return prefix + ":" + langTag.String()
		}
	}

	itemRes, err := NewResource(
		itemPat,
		nil,
		constText("Item"),
		constText("Item desc"),
		testGetHTML(),
		nil,
		ResourceConfig{
			DocPath:         routepath.MustPath("/docs/item"),
			ModifiedSuccess: localized("modified"),
			Post: &Post{
				Requests:       map[mediatype.Type]schema.RootFunc{mediatype.URLEncoded: nil},
				MaxContentSize: 1024,
			},
			Patch: &Patch{
				ContentTypes:   mediatype.Types{mediatype.MergePatchJSON},
				MaxContentSize: 1024,
			},
			Delete: &Delete{
				Redirect: routepath.MustPath("/"),
				Success:  localized("deleted"),
			},
		},
	)
	if err != nil {
		t.Fatalf("NewResource(item): %v", err)
	}

	fileRes, err := NewResource(
		filePat,
		nil,
		constText("File"),
		constText("File desc"),
		Get{Responses: Responses{{
			Type: mediatype.TextPlain,
			Schema: func(language.Tag) schema.Root {
				s := schema.New(schema.String)
				s.XConstraints.MaxBytes = 1024
				return schema.NewRootFrom(routepath.MustPath("/docs/schemas/file"), s)
			},
		}}},
		nil,
		ResourceConfig{
			DocPath:         routepath.MustPath("/docs/file"),
			ModifiedSuccess: localized("file-modified"),
			Put:             &Put{},
		},
	)
	if err != nil {
		t.Fatalf("NewResource(file): %v", err)
	}

	m := NewMeta(Config{}, Resources{itemPat: itemRes, filePat: fileRes})

	for _, langTag := range i18n.SupportedLanguages {
		item := m.Must(itemPat, langTag, nil)
		wantModified := "modified:" + langTag.String()
		if got := item.ModifiedSuccess(); got != wantModified {
			t.Errorf("Must(itemPat, %s).ModifiedSuccess() = %q, want %q", langTag, got, wantModified)
		}
		wantDeleted := "deleted:" + langTag.String()
		if got := item.DeleteSuccess(); got != wantDeleted {
			t.Errorf("Must(itemPat, %s).DeleteSuccess() = %q, want %q", langTag, got, wantDeleted)
		}
		file := m.Must(filePat, langTag, nil)
		wantFileModified := "file-modified:" + langTag.String()
		if got := file.ModifiedSuccess(); got != wantFileModified {
			t.Errorf("Must(filePat, %s).ModifiedSuccess() = %q, want %q", langTag, got, wantFileModified)
		}
	}
}

func TestInstance_MethodsAndPanics(t *testing.T) {
	itemPat := routepath.MustPath("/item")
	getOnlyPat := routepath.MustPath("/readonly")

	itemRes, err := NewResource(
		itemPat,
		nil,
		constText("Item"),
		constText("Item desc"),
		Get{Responses: Responses{{Type: mediatype.HTML, CacheControl: cache.NoCache}}},
		nil,
		ResourceConfig{
			DocPath:         routepath.MustPath("/docs/item"),
			ModifiedSuccess: constText("Item modified"),
			Post: &Post{
				Requests:       map[mediatype.Type]schema.RootFunc{mediatype.URLEncoded: nil},
				MaxContentSize: 1024,
				Preferences:    prefer.Preferences{prefer.ReturnMinimal, prefer.ReturnRepresentation},
			},
			Patch: &Patch{
				ContentTypes:   mediatype.Types{mediatype.MergePatchJSON},
				MaxContentSize: 1024,
				Preferences:    prefer.Preferences{prefer.HandlingLenient, prefer.ReturnMinimal},
			},
		},
	)
	if err != nil {
		t.Fatalf("NewResource(item): %v", err)
	}
	getOnlyRes, err := NewResource(
		getOnlyPat,
		nil,
		constText("ReadOnly"),
		constText("ReadOnly desc"),
		testGetHTML(),
		nil,
		ResourceConfig{DocPath: routepath.MustPath("/docs/readonly")},
	)
	if err != nil {
		t.Fatalf("NewResource(readonly): %v", err)
	}

	m := NewMeta(Config{}, Resources{itemPat: itemRes, getOnlyPat: getOnlyRes})
	item := m.Must(itemPat, language.English, nil)
	readOnly := m.Must(getOnlyPat, language.English, nil)

	if link := item.Link(weblinking.Up); link.Rel() != weblinking.Up || link.Target() != "/item" || link.Title() != "Item" {
		t.Errorf("item.Link(Up) = %+v, want rel=up target=/item title=Item", link)
	}

	postHeaders := item.PostHeaders(mediatype.HTML, routepath.Path{}, prefer.ReturnMinimal)
	if got := postHeaders.Get("Preference-Applied"); got != string(prefer.ReturnMinimal) {
		t.Errorf("PostHeaders Preference-Applied = %q, want %q", got, prefer.ReturnMinimal)
	}
	if got := postHeaders.Get("Cache-Control"); got != cache.NoCache.String() {
		t.Errorf("PostHeaders Cache-Control = %q, want %q", got, cache.NoCache)
	}
	if got := postHeaders.Get("Location"); got != "" {
		t.Errorf("PostHeaders Location = %q, want empty for non-201", got)
	}
	if got := postHeaders.Get("Content-Location"); got != "" {
		t.Errorf("PostHeaders Content-Location = %q, want empty for non-201", got)
	}

	patchHeaders := item.PatchHeaders(mediatype.Type{}, prefer.HandlingLenient)
	if got := patchHeaders.Get("Preference-Applied"); got != string(prefer.HandlingLenient) {
		t.Errorf("PatchHeaders Preference-Applied = %q, want %q", got, prefer.HandlingLenient)
	}
	if got := patchHeaders.Get("Cache-Control"); got != "" {
		t.Errorf("PatchHeaders Cache-Control = %q, want empty for zero responseType", got)
	}

	assertPanics(t, "GetHeaders zero responseType", func() { item.GetHeaders(mediatype.Type{}) })
	assertPanics(t, "PostHeaders unsupported preference", func() { item.PostHeaders(mediatype.HTML, routepath.Path{}, prefer.HandlingLenient) })
	assertPanics(t, "PostHeaders unexpected location on 200", func() { item.PostHeaders(mediatype.HTML, routepath.MustPath("/item")) })
	assertPanics(t, "PatchHeaders unsupported preference", func() { item.PatchHeaders(mediatype.HTML, prefer.ReturnRepresentation) })
	assertPanics(t, "PostHeaders on GET-only resource", func() { readOnly.PostHeaders(mediatype.HTML, routepath.Path{}) })
	assertPanics(t, "PatchHeaders on GET-only resource", func() { readOnly.PatchHeaders(mediatype.HTML) })
	assertPanics(t, "PutHeaders on GET-only resource", func() { readOnly.PutHeaders() })
	assertPanics(t, "DeleteLinks on GET-only resource", func() { readOnly.DeleteLinks() })

	colPat := routepath.MustPath("/items")
	colItemPat := routepath.MustTemplate("/items/{id}")
	colItemRes, err := NewResource(
		colItemPat,
		map[routepath.Param]schema.Schema{routepath.MustParam("id"): schema.New(schema.String)},
		constText("Collection Item"),
		constText("Collection Item desc"),
		Get{Responses: Responses{{Type: mediatype.HTML, CacheControl: cache.NoCache}}},
		nil,
		ResourceConfig{DocPath: routepath.MustPath("/docs/items/item")},
	)
	if err != nil {
		t.Fatalf("NewResource(colItem): %v", err)
	}
	colRes, err := NewResource(
		colPat,
		nil,
		constText("Items"),
		constText("Items desc"),
		testGetHTML(),
		nil,
		ResourceConfig{
			DocPath:         routepath.MustPath("/docs/items"),
			ModifiedSuccess: constText("Item created"),
			Post: &Post{
				Requests:       map[mediatype.Type]schema.RootFunc{mediatype.URLEncoded: nil},
				MaxContentSize: 1024,
				Preferences:    prefer.Preferences{prefer.ReturnMinimal, prefer.ReturnRepresentation},
				SuccessStatus:  http.StatusCreated,
				Resource:       colItemPat,
			},
		},
	)
	if err != nil {
		t.Fatalf("NewResource(col): %v", err)
	}
	colMeta := NewMeta(Config{}, Resources{colPat: colRes, colItemPat: colItemRes})
	col := colMeta.Must(colPat, language.English, nil)
	createdPath := routepath.MustPath("/items/1")

	minimalHeaders := col.PostHeaders(mediatype.Type{}, createdPath, prefer.ReturnMinimal)
	if got := minimalHeaders.Get("Location"); got != createdPath.String() {
		t.Errorf("201 minimal Location = %q, want %q", got, createdPath.String())
	}
	if got := minimalHeaders.Get("Content-Location"); got != "" {
		t.Errorf("201 minimal Content-Location = %q, want empty", got)
	}
	if got := minimalHeaders.Get("Cache-Control"); got != "" {
		t.Errorf("201 minimal Cache-Control = %q, want empty", got)
	}
	if got := minimalHeaders.Get("Preference-Applied"); got != string(prefer.ReturnMinimal) {
		t.Errorf("201 minimal Preference-Applied = %q, want %q", got, prefer.ReturnMinimal)
	}

	reprHeaders := col.PostHeaders(mediatype.HTML, createdPath, prefer.ReturnRepresentation)
	if got := reprHeaders.Get("Location"); got != createdPath.String() {
		t.Errorf("201 representation Location = %q, want %q", got, createdPath.String())
	}
	if got := reprHeaders.Get("Content-Location"); got != createdPath.String() {
		t.Errorf("201 representation Content-Location = %q, want %q", got, createdPath.String())
	}
	if got := reprHeaders.Get("Cache-Control"); got != cache.NoCache.String() {
		t.Errorf("201 representation Cache-Control = %q, want %q", got, cache.NoCache)
	}
	if got := reprHeaders.Get("Preference-Applied"); got != string(prefer.ReturnRepresentation) {
		t.Errorf("201 representation Preference-Applied = %q, want %q", got, prefer.ReturnRepresentation)
	}

	assertPanics(t, "PostHeaders zero location on 201", func() { col.PostHeaders(mediatype.HTML, routepath.Path{}) })
	assertPanics(t, "PostHeaders wrong location on 201", func() { col.PostHeaders(mediatype.HTML, routepath.MustPath("/other/1")) })
}

func assertPanics(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatalf("%s: expected panic, did not panic", name)
		}
	}()
	fn()
}

func TestInstance_QueryHelpers(t *testing.T) {
	itemPat := routepath.MustTemplate("/texts/{textID}")
	searchPat := routepath.MustPath("/suggestions")

	res, err := NewResource(
		searchPat,
		nil,
		constText("Suggestions"),
		constText("Suggestions desc"),
		Get{
			Responses: Responses{{Type: mediatype.HTML}},
			QueryParams: []QueryParam{
				{Name: "text", Schema: schema.New(schema.String), Description: constText("Text")},
				{Name: "limit", Schema: schema.New(schema.Integer).WithMinimum(1).WithMaximum(100).WithDefault(int64(5)), Description: constText("Limit")},
				{Name: "offset", Schema: schema.New(schema.Integer), Description: constText("Offset")},
				{Name: "req", Schema: schema.New(schema.Integer), Description: constText("Required int"), Required: true},
				{Name: "source", Schema: schema.From(routepath.Path{}), Description: constText("Source"), Accepts: []routepath.Pattern{itemPat}},
			},
		},
		nil,
		ResourceConfig{DocPath: routepath.MustPath("/docs/suggestions")},
	)
	if err != nil {
		t.Fatalf("NewResource(search): %v", err)
	}
	rg := NewMeta(Config{}, Resources{searchPat: res}).Must(searchPat, language.English, nil)

	t.Run("HasQueryParam and QueryString", func(t *testing.T) {
		q := url.Values{"text": {"hello"}, "limit": {""}}
		if !rg.HasQueryParam(q, "text") {
			t.Error("HasQueryParam(text) = false, want true")
		}
		if !rg.HasQueryParam(q, "limit") {
			t.Error("HasQueryParam(limit) = false for present empty param, want true")
		}
		if rg.HasQueryParam(q, "source") {
			t.Error("HasQueryParam(source) = true, want false")
		}
		if got := rg.QueryString(q, "text"); got != "hello" {
			t.Errorf("QueryString(text) = %q, want %q", got, "hello")
		}
		if got := rg.QueryString(q, "source"); got != "" {
			t.Errorf("QueryString(source) = %q, want empty", got)
		}
		assertPanics(t, "HasQueryParam undeclared", func() { rg.HasQueryParam(q, "unknown") })
		assertPanics(t, "QueryString undeclared", func() { rg.QueryString(q, "unknown") })
	})

	t.Run("QueryInt", func(t *testing.T) {
		if got, err := rg.QueryInt(url.Values{}, "limit"); err != nil || got != 5 {
			t.Errorf("QueryInt(absent with default) = (%d, %v), want (5, nil)", got, err)
		}
		if got, err := rg.QueryInt(url.Values{}, "offset"); err != nil || got != 0 {
			t.Errorf("QueryInt(absent without default) = (%d, %v), want (0, nil)", got, err)
		}
		if got, err := rg.QueryInt(url.Values{"limit": {"42"}}, "limit"); err != nil || got != 42 {
			t.Errorf("QueryInt(42) = (%d, %v), want (42, nil)", got, err)
		}

		errCases := []struct {
			name     string
			q        url.Values
			param    string
			wantCode errs.Code
			wantLim  int64
			wantAct  int64
		}{
			{name: "required missing", q: url.Values{}, param: "req", wantCode: errs.CodeRequired},
			{name: "present empty", q: url.Values{"limit": {""}}, param: "limit", wantCode: errs.CodeType},
			{name: "non-int", q: url.Values{"limit": {"abc"}}, param: "limit", wantCode: errs.CodeType},
			{name: "below minimum", q: url.Values{"limit": {"0"}}, param: "limit", wantCode: errs.CodeMinimum, wantLim: 1, wantAct: 0},
			{name: "above maximum", q: url.Values{"limit": {"101"}}, param: "limit", wantCode: errs.CodeMaximum, wantLim: 100, wantAct: 101},
		}
		for _, tc := range errCases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := rg.QueryInt(tc.q, tc.param)
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				coded, ok := errors.AsType[*errs.Coded](err)
				if !ok {
					t.Fatalf("error type = %T, want *errs.Coded", err)
				}
				if coded.Code() != tc.wantCode {
					t.Fatalf("code = %q, want %q", coded.Code(), tc.wantCode)
				}
				if tc.wantCode == errs.CodeType {
					if exp := errs.ParamOr(*coded, errs.Expected, schema.Type("")); exp != schema.Integer {
						t.Errorf("expected param = %q, want %q", exp, schema.Integer)
					}
					if act := errs.ParamOr(*coded, errs.Actual, schema.Type("")); act != schema.String {
						t.Errorf("actual param = %q, want %q", act, schema.String)
					}
				}
				if tc.wantCode == errs.CodeMinimum || tc.wantCode == errs.CodeMaximum {
					if lim := errs.ParamOr(*coded, errs.Limit, int64(-1)); lim != tc.wantLim {
						t.Errorf("limit param = %d, want %d", lim, tc.wantLim)
					}
					if act := errs.ParamOr(*coded, errs.Actual, int64(-1)); act != tc.wantAct {
						t.Errorf("actual param = %d, want %d", act, tc.wantAct)
					}
				}
			})
		}

		assertPanics(t, "QueryInt undeclared", func() { _, _ = rg.QueryInt(url.Values{}, "unknown") })
		assertPanics(t, "QueryInt non-integer", func() { _, _ = rg.QueryInt(url.Values{}, "text") })
	})

	t.Run("MatchQueryParam", func(t *testing.T) {
		pat, params, ok := rg.MatchQueryParam(url.Values{"source": {"/texts/42"}}, "source")
		if !ok || pat != itemPat || params[routepath.MustParam("textID")] != "42" {
			t.Fatalf("MatchQueryParam(/texts/42) = (%v, %v, %v), want (%v, {textID:42}, true)", pat, params, ok, itemPat)
		}
		if pat, params, ok := rg.MatchQueryParam(url.Values{"source": {""}}, "source"); ok || pat != nil || params != nil {
			t.Errorf("MatchQueryParam(empty) = (%v, %v, %v), want (nil, nil, false)", pat, params, ok)
		}
		if pat, params, ok := rg.MatchQueryParam(url.Values{"source": {"/other/42"}}, "source"); ok || pat != nil || params != nil {
			t.Errorf("MatchQueryParam(non-match) = (%v, %v, %v), want (nil, nil, false)", pat, params, ok)
		}
		assertPanics(t, "MatchQueryParam undeclared", func() { rg.MatchQueryParam(url.Values{}, "unknown") })
		assertPanics(t, "MatchQueryParam no Accepts", func() { rg.MatchQueryParam(url.Values{}, "text") })
	})

	t.Run("Meta.Escape and Must panic on missing params", func(t *testing.T) {
		parentPat := routepath.MustPath("/items")
		parentRes, err := NewResource(parentPat, nil, constText("Items"), constText("Items desc"), testGetHTML(), nil, ResourceConfig{
			DocPath: routepath.MustPath("/docs/items"),
		})
		if err != nil {
			t.Fatalf("NewResource(parent): %v", err)
		}
		childTmpl := routepath.MustTemplate("/items/{id}")
		childRes, err := NewResource(
			childTmpl,
			map[routepath.Param]schema.Schema{routepath.MustParam("id"): schema.New(schema.String)},
			constText("Item"),
			constText("Item desc"),
			testGetHTML(),
			Links{NewMetaLink(weblinking.Up, parentPat, constText("Items"))},
			ResourceConfig{DocPath: routepath.MustPath("/docs/items/item")},
		)
		if err != nil {
			t.Fatalf("NewResource(child): %v", err)
		}
		m := NewMeta(Config{}, Resources{parentPat: parentRes, childTmpl: childRes})

		esc := m.Escape(childTmpl, language.English)
		if esc.Target() != "/items" || esc.Title() != "Items" {
			t.Errorf("m.Escape(childTmpl) = %+v, want target=/items title=Items", esc)
		}
		assertPanics(t, "Must template with nil params", func() {
			m.Must(childTmpl, language.English, nil)
		})
	})

	t.Run("conditional parameterized link omitted unless expanded", func(t *testing.T) {
		itemPat := routepath.MustTemplate("/items/{id}")
		relatedPat := routepath.MustTemplate("/items/{id}/related")
		idParams := map[routepath.Param]schema.Schema{routepath.MustParam("id"): schema.New(schema.String)}

		itemRes, err := NewResource(
			itemPat,
			idParams,
			constText("Item"),
			constText("Item desc"),
			testGetHTML(),
			Links{
				NewMetaLink(weblinking.Related, relatedPat, constText("Related")).Conditional(),
			},
			ResourceConfig{DocPath: routepath.MustPath("/docs/items/item")},
		)
		if err != nil {
			t.Fatalf("NewResource(item): %v", err)
		}
		relatedRes, err := NewResource(
			relatedPat,
			idParams,
			constText("Related"),
			constText("Related desc"),
			testGetHTML(),
			nil,
			ResourceConfig{DocPath: routepath.MustPath("/docs/items/related")},
		)
		if err != nil {
			t.Fatalf("NewResource(related): %v", err)
		}

		m := NewMeta(Config{}, Resources{itemPat: itemRes, relatedPat: relatedRes})
		inst := m.Must(itemPat, language.English, map[routepath.Param]string{routepath.MustParam("id"): "42"})

		if got := inst.Links(mediatype.HTML, nil).Filter(weblinking.Related); len(got) != 0 {
			t.Errorf("omitted from expand: got %v, want empty", got)
		}
		if got := inst.Links(mediatype.HTML, map[routepath.Pattern][]LinkExpand{relatedPat: {}}).Filter(weblinking.Related); len(got) != 0 {
			t.Errorf("empty expand slice: got %v, want empty", got)
		}
		expanded := inst.Links(mediatype.HTML, map[routepath.Pattern][]LinkExpand{
			relatedPat: {{Title: "Custom Related"}},
		}).Filter(weblinking.Related)
		if len(expanded) != 1 || expanded[0].Target() != "/items/42/related" || expanded[0].Title() != "Custom Related" {
			t.Errorf("expanded: got %+v, want target=/items/42/related title='Custom Related'", expanded)
		}
	})

	t.Run("NewPathLink emits external links and Config.SpecsPath controls describedby spec link", func(t *testing.T) {
		rootPat := routepath.MustPath("/")
		docsPat := routepath.MustPath("/docs")
		specsPat := routepath.MustPath("/docs/specs")
		otherPat := routepath.MustPath("/other")

		rootRes, err := NewResource(rootPat, nil, constText("Home"), constText("Home desc"), testGetHTML(), Links{
			NewPathLink(weblinking.ServiceDoc, docsPat, constText("Documentation"), constText("Docs desc")),
			NewPathLink(weblinking.ServiceDesc, specsPat, constText("OpenAPI"), constText("Spec desc")).WithType(mediatype.OpenAPIJSON),
		}, ResourceConfig{
			DocPath: routepath.MustPath("/docs/home"),
		})
		if err != nil {
			t.Fatalf("NewResource(root): %v", err)
		}
		otherRes, err := NewResource(otherPat, nil, constText("Other"), constText("Other desc"), testGetHTML(), nil, ResourceConfig{
			DocPath: routepath.MustPath("/docs/other"),
		})
		if err != nil {
			t.Fatalf("NewResource(other): %v", err)
		}

		withSpecs := NewMeta(Config{RootPath: rootPat, SpecsPath: specsPat}, Resources{rootPat: rootRes, otherPat: otherRes})

		rootLinks := withSpecs.Must(rootPat, language.English, nil).Links(mediatype.HTML, nil)
		if docLinks := rootLinks.Filter(weblinking.ServiceDoc); len(docLinks) != 1 || docLinks[0].Target() != docsPat.String() || docLinks[0].Title() != "Documentation" || !docLinks[0].Type().IsZero() {
			t.Errorf("RootPath service-doc = %+v, want %s (title=Documentation, no type)", docLinks, docsPat)
		}
		if descLinks := rootLinks.Filter(weblinking.ServiceDesc); len(descLinks) != 1 || descLinks[0].Target() != specsPat.String() || descLinks[0].Title() != "OpenAPI" || descLinks[0].Type() != mediatype.OpenAPIJSON {
			t.Errorf("RootPath service-desc = %+v, want %s (%s)", descLinks, specsPat, mediatype.OpenAPIJSON)
		}

		otherLinks := withSpecs.Must(otherPat, language.English, nil).Links(mediatype.HTML, nil)
		if svc := otherLinks.Filter(weblinking.ServiceDoc, weblinking.ServiceDesc); len(svc) != 0 {
			t.Errorf("non-root resource emitted service links: %+v", svc)
		}
		var hasSpecsDescribedBy bool
		for _, l := range otherLinks.Filter(weblinking.DescribedBy) {
			if l.Target() == specsPat.String() && l.Type() == mediatype.OpenAPIJSON {
				hasSpecsDescribedBy = true
			}
		}
		if !hasSpecsDescribedBy {
			t.Errorf("expected describedby %s (%s) when SpecsPath configured, got %+v", specsPat, mediatype.OpenAPIJSON, otherLinks.Filter(weblinking.DescribedBy))
		}

		withoutSpecs := NewMeta(Config{RootPath: rootPat}, Resources{otherPat: otherRes})
		for _, l := range withoutSpecs.Must(otherPat, language.English, nil).Links(mediatype.HTML, nil).Filter(weblinking.DescribedBy) {
			if l.Type() == mediatype.OpenAPIJSON {
				t.Errorf("unexpected OpenAPI describedby link when SpecsPath is zero: %+v", l)
			}
		}
	})

	t.Run("Escape resolves Collection directly and via parameterized child", func(t *testing.T) {
		colPat := routepath.MustPath("/items")
		itemPat := routepath.MustTemplate("/items/{id}")
		editPat := routepath.MustTemplate("/items/{id}/edit")
		idParams := map[routepath.Param]schema.Schema{routepath.MustParam("id"): schema.New(schema.String)}

		colRes, err := NewResource(colPat, nil, constText("Items"), constText("Items desc"), testGetHTML(), nil, ResourceConfig{
			DocPath: routepath.MustPath("/docs/items"),
		})
		if err != nil {
			t.Fatalf("NewResource(col): %v", err)
		}
		itemRes, err := NewResource(itemPat, idParams, constText("Item"), constText("Item desc"), testGetHTML(), Links{
			NewMetaLink(weblinking.Collection, colPat, constText("Items")),
		}, ResourceConfig{
			DocPath: routepath.MustPath("/docs/items/item"),
		})
		if err != nil {
			t.Fatalf("NewResource(item): %v", err)
		}
		editRes, err := NewResource(editPat, idParams, constText("Edit"), constText("Edit desc"), testGetHTML(), Links{
			NewMetaLink(weblinking.About, itemPat, constText("Item")),
		}, ResourceConfig{
			DocPath: routepath.MustPath("/docs/items/edit"),
		})
		if err != nil {
			t.Fatalf("NewResource(edit): %v", err)
		}

		m := NewMeta(Config{}, Resources{colPat: colRes, itemPat: itemRes, editPat: editRes})

		itemEsc := m.Must(itemPat, language.English, map[routepath.Param]string{routepath.MustParam("id"): "1"}).Escape()
		if itemEsc.Rel() != weblinking.Collection || itemEsc.Target() != "/items" || itemEsc.Title() != "Items" {
			t.Errorf("item Instance.Escape() = %+v, want rel=collection target=/items title=Items", itemEsc)
		}

		editEsc := m.Escape(editPat, language.English)
		if editEsc.Rel() != weblinking.Collection || editEsc.Target() != "/items" || editEsc.Title() != "Items" {
			t.Errorf("Meta.Escape(editPat) = %+v, want rel=collection target=/items title=Items", editEsc)
		}
	})

	t.Run("Links honors expand title overrides on non-conditional static paths", func(t *testing.T) {
		colPat := routepath.MustPath("/items")
		relatedPat := routepath.MustPath("/related")

		colRes, err := NewResource(colPat, nil, constText("Items"), constText("Items desc"), testGetHTML(), Links{
			NewMetaLink(weblinking.Related, relatedPat, constText("Related")),
		}, ResourceConfig{
			DocPath: routepath.MustPath("/docs/items"),
		})
		if err != nil {
			t.Fatalf("NewResource(col): %v", err)
		}
		relatedRes, err := NewResource(relatedPat, nil, constText("Default Related"), constText("Related desc"), testGetHTML(), nil, ResourceConfig{
			DocPath: routepath.MustPath("/docs/related"),
		})
		if err != nil {
			t.Fatalf("NewResource(related): %v", err)
		}

		m := NewMeta(Config{}, Resources{colPat: colRes, relatedPat: relatedRes})
		inst := m.Must(colPat, language.English, nil)

		defaultLinks := inst.Links(mediatype.HTML, nil).Filter(weblinking.Related)
		if len(defaultLinks) != 1 || defaultLinks[0].Target() != "/related" || defaultLinks[0].Title() != "Default Related" {
			t.Errorf("default static link = %+v, want target=/related title='Default Related'", defaultLinks)
		}

		overridden := inst.Links(mediatype.HTML, map[routepath.Pattern][]LinkExpand{
			relatedPat: {{Title: "Overridden Title"}},
		}).Filter(weblinking.Related)
		if len(overridden) != 1 || overridden[0].Target() != "/related" || overridden[0].Title() != "Overridden Title" {
			t.Errorf("expanded static link = %+v, want target=/related title='Overridden Title'", overridden)
		}
	})
}

func TestResource_CORSHeaders(t *testing.T) {
	itemPat := routepath.MustTemplate("/items/{id}")
	roPat := routepath.MustPath("/ro")

	roRes, err := NewResource(roPat, nil, constText("RO"), constText("RO desc"), testGetHTML(), nil, ResourceConfig{
		DocPath: routepath.MustPath("/docs/ro"),
	})
	if err != nil {
		t.Fatalf("NewResource(ro): %v", err)
	}

	rwRes, err := NewResource(
		itemPat,
		map[routepath.Param]schema.Schema{routepath.MustParam("id"): schema.New(schema.String)},
		constText("RW"),
		constText("RW desc"),
		testGetHTML(),
		nil,
		ResourceConfig{
			DocPath:         routepath.MustPath("/docs/rw"),
			ModifiedSuccess: constText("Modified"),
			Post: &Post{
				Requests:       map[mediatype.Type]schema.RootFunc{mediatype.URLEncoded: nil},
				MaxContentSize: 1024,
				Preferences:    prefer.Preferences{prefer.ReturnMinimal},
			},
			Patch: &Patch{
				ContentTypes:   mediatype.Types{mediatype.MergePatchJSON},
				MaxContentSize: 1024,
			},
			Delete: &Delete{
				Redirect: roPat,
				Success:  constText("Deleted"),
			},
		},
	)
	if err != nil {
		t.Fatalf("NewResource(rw): %v", err)
	}

	t.Run("preflight headers", func(t *testing.T) {
		h := rwRes.CORSHeaders(true)
		if got := h.Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Allow-Origin = %q, want *", got)
		}
		if got := h.Get("Access-Control-Allow-Methods"); got != "DELETE, GET, HEAD, OPTIONS, PATCH, POST" {
			t.Errorf("Allow-Methods = %q, want %q", got, "DELETE, GET, HEAD, OPTIONS, PATCH, POST")
		}
		if got := h.Get("Access-Control-Allow-Headers"); got != "*" {
			t.Errorf("Allow-Headers = %q, want *", got)
		}
		if got := h.Get("Access-Control-Max-Age"); got != corsMaxAge {
			t.Errorf("Max-Age = %q, want %q", got, corsMaxAge)
		}
		if got := h.Get("Access-Control-Expose-Headers"); got != "" {
			t.Errorf("preflight unexpectedly set Expose-Headers = %q", got)
		}
	})

	t.Run("actual response headers", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			res        *Resource
			wantExpose string
		}{
			{
				name:       "read-only",
				res:        roRes,
				wantExpose: "Allow, Content-Disposition, Content-Location, ETag, Link, Location, Vary",
			},
			{
				name:       "post with preferences and patch",
				res:        rwRes,
				wantExpose: "Allow, Content-Disposition, Content-Location, ETag, Link, Location, Vary, Accept-Post, Accept-Patch, Preference-Applied",
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				h := tc.res.CORSHeaders(false)
				if got := h.Get("Access-Control-Allow-Origin"); got != "*" {
					t.Errorf("Allow-Origin = %q, want *", got)
				}
				if got := h.Get("Access-Control-Expose-Headers"); got != tc.wantExpose {
					t.Errorf("Expose-Headers = %q, want %q", got, tc.wantExpose)
				}
				for _, preflightOnly := range []string{
					"Access-Control-Allow-Methods",
					"Access-Control-Allow-Headers",
					"Access-Control-Max-Age",
				} {
					if got := h.Get(preflightOnly); got != "" {
						t.Errorf("actual response unexpectedly set %s = %q", preflightOnly, got)
					}
				}
			})
		}
	})

	t.Run("Instance.OptionsHeaders omits Access-Control headers", func(t *testing.T) {
		m := NewMeta(Config{}, Resources{roPat: roRes, itemPat: rwRes})
		opt := m.Must(itemPat, language.English, map[routepath.Param]string{routepath.MustParam("id"): "1"}).OptionsHeaders()
		for k := range opt {
			if strings.HasPrefix(k, "Access-Control-") {
				t.Errorf("OptionsHeaders unexpectedly included %s", k)
			}
		}
	})
}
