package meta

import (
	"customcomplete/internal/httpath"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/schema"
	"customcomplete/internal/weblinking"
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/language"
)

func mustNewMetaPath(t *testing.T, pat httpath.Pattern, pathParams map[httpath.PathParam]schema.Schema, title string, links Links, cfg MetaPathConfig) *Path {
	t.Helper()
	mp, err := NewMetaPath(pat, pathParams, constText(title), constText(title+" desc"), testGetHTML(), links, cfg)
	if err != nil {
		t.Fatalf("NewMetaPath(%s) failed: %v", pat, err)
	}
	return mp
}

func TestMergeMeta(t *testing.T) {
	idParam := map[httpath.PathParam]schema.Schema{
		"id": schema.New(schema.String),
	}

	t.Run("valid merge across multiple maps", func(t *testing.T) {
		itemsPath := httpath.MustPath("/items")
		itemPat := httpath.MustPathTemplate("/items/{id}")
		deletePat := httpath.MustPathTemplate("/items/{id}/delete")
		docsPath := httpath.MustPath("/docs")

		m1 := Meta{
			itemsPath: mustNewMetaPath(t, itemsPath, nil, "Items", Links{
				NewMetaLink(weblinking.Item, itemPat, constText("Item")),
				NewMetaLink(weblinking.ServiceDoc, docsPath, constText("Docs")),
			}, MetaPathConfig{
				Post: &Post{Resource: itemPat},
			}),
		}
		m2 := Meta{
			itemPat: mustNewMetaPath(t, itemPat, idParam, "Item", Links{
				NewMetaLink(weblinking.Up, itemsPath, constText("Items")),
			}, MetaPathConfig{
				Delete: &Delete{Fallback: deletePat, Redirect: itemsPath},
			}),
			deletePat: mustNewMetaPath(t, deletePat, idParam, "Delete Item", Links{
				NewMetaLink(weblinking.Up, itemPat, constText("Item")),
			}, MetaPathConfig{}),
			docsPath: mustNewMetaPath(t, docsPath, nil, "Docs", nil, MetaPathConfig{}),
		}

		merged, err := MergeMeta(m1, m2)
		if err != nil {
			t.Fatalf("MergeMeta returned unexpected error: %v", err)
		}
		if len(merged) != 4 {
			t.Fatalf("len(merged) = %d, want 4", len(merged))
		}
	})

	t.Run("rejects duplicate identical pattern without panicking", func(t *testing.T) {
		p := httpath.MustPath("/dup")
		m1 := Meta{p: mustNewMetaPath(t, p, nil, "Dup1", nil, MetaPathConfig{})}
		m2 := Meta{p: mustNewMetaPath(t, p, nil, "Dup2", nil, MetaPathConfig{})}

		if _, err := MergeMeta(m1, m2); err == nil {
			t.Fatal("MergeMeta expected error on duplicate pattern, got nil")
		}
	})

	t.Run("rejects nil *Path entry", func(t *testing.T) {
		p := httpath.MustPath("/nil")
		m := Meta{p: nil}

		_, err := MergeMeta(m)
		if err == nil {
			t.Fatal("MergeMeta expected error on nil *Path entry, got nil")
		}
		if !strings.Contains(err.Error(), "/nil") {
			t.Errorf("error %q should mention /nil", err)
		}
	})

	t.Run("rejects missing Post.Resource", func(t *testing.T) {
		p := httpath.MustPath("/items")
		missing := httpath.MustPathTemplate("/items/{id}")
		m := Meta{
			p: mustNewMetaPath(t, p, nil, "Items", nil, MetaPathConfig{
				Post: &Post{Resource: missing},
			}),
		}

		if _, err := MergeMeta(m); err == nil {
			t.Fatal("MergeMeta expected error for missing Post.Resource, got nil")
		}
	})

	t.Run("rejects missing Delete.Fallback", func(t *testing.T) {
		itemPat := httpath.MustPathTemplate("/items/{id}")
		missingFallback := httpath.MustPathTemplate("/items/{id}/delete")
		m := Meta{
			itemPat: mustNewMetaPath(t, itemPat, idParam, "Item", nil, MetaPathConfig{
				Delete: &Delete{Fallback: missingFallback, Redirect: httpath.MustPath("/items")},
			}),
		}

		if _, err := MergeMeta(m); err == nil {
			t.Fatal("MergeMeta expected error for missing Delete.Fallback, got nil")
		}
	})

	t.Run("rejects missing parameterized MetaLink", func(t *testing.T) {
		itemsPath := httpath.MustPath("/items")
		missingItem := httpath.MustPathTemplate("/items/{id}")
		m := Meta{
			itemsPath: mustNewMetaPath(t, itemsPath, nil, "Items", Links{
				NewMetaLink(weblinking.Item, missingItem, constText("Item")),
			}, MetaPathConfig{}),
		}

		if _, err := MergeMeta(m); err == nil {
			t.Fatal("MergeMeta expected error for missing parameterized MetaLink, got nil")
		}
	})

	t.Run("rejects missing static MetaLink", func(t *testing.T) {
		itemsPath := httpath.MustPath("/items")
		missingDocs := httpath.MustPath("/docs")
		m := Meta{
			itemsPath: mustNewMetaPath(t, itemsPath, nil, "Items", Links{
				NewMetaLink(weblinking.ServiceDoc, missingDocs, constText("Docs")),
			}, MetaPathConfig{}),
		}

		if _, err := MergeMeta(m); err == nil {
			t.Fatal("MergeMeta expected error for missing static MetaLink, got nil")
		}
	})

	t.Run("reports all simultaneous issues via errors.Join", func(t *testing.T) {
		dup := httpath.MustPath("/dup")
		itemPat := httpath.MustPathTemplate("/items/{id}")
		missingResource := httpath.MustPath("/missing-res")
		missingFallback := httpath.MustPathTemplate("/items/{id}/delete")
		missingLink := httpath.MustPathTemplate("/items/{id}/status")

		m1 := Meta{
			dup: mustNewMetaPath(t, dup, nil, "Dup1", nil, MetaPathConfig{
				Post: &Post{Resource: missingResource},
			}),
			itemPat: mustNewMetaPath(t, itemPat, idParam, "Item", Links{
				NewMetaLink(weblinking.Status, missingLink, constText("Status")),
			}, MetaPathConfig{
				Delete: &Delete{Fallback: missingFallback, Redirect: httpath.MustPath("/items")},
			}),
		}
		m2 := Meta{
			dup: mustNewMetaPath(t, dup, nil, "Dup2", nil, MetaPathConfig{}),
		}

		_, err := MergeMeta(m1, m2)
		if err == nil {
			t.Fatal("MergeMeta expected error, got nil")
		}
		msg := err.Error()
		for _, want := range []string{
			"duplicate meta entry for path /dup",
			missingResource.String(),
			missingFallback.String(),
			missingLink.String(),
		} {
			if !strings.Contains(msg, want) {
				t.Errorf("joined error %q missing substring %q", msg, want)
			}
		}
	})
}

func TestMetaAccessorsAndSchemas(t *testing.T) {
	idParam := httpath.MustPathParam("id")
	params := map[httpath.PathParam]schema.Schema{
		idParam: schema.New(schema.String),
	}

	rootPath := httpath.MustPath("/")
	itemsPath := httpath.MustPath("/items")
	itemPat := httpath.MustPathTemplate("/items/{id}")

	getSchema := func(lang language.Tag) schema.Root {
		return schema.NewRoot(httpath.MustPath("/docs/schemas/items/item"), map[string]schema.Schema{
			"name":     schema.New(schema.String),
			"readonly": schema.New(schema.String).AsReadOnly(),
		})
	}
	postSchema := func(lang language.Tag) schema.Root {
		return schema.NewRoot(httpath.MustPath("/docs/schemas/items/create"), map[string]schema.Schema{
			"name": schema.New(schema.String),
		})
	}

	itemMeta, err := NewMetaPath(
		itemPat,
		params,
		constText("Item"),
		constText("Item desc"),
		Get{
			Responses: Responses{
				{Type: mediatypes.HTML},
				{Type: mediatypes.JSON, Schema: getSchema},
			},
		},
		Links{
			NewMetaLink(weblinking.Up, itemsPath, constText("Back to items")),
			NewMetaLink(weblinking.Collection, itemsPath, nil),
		},
		MetaPathConfig{
			Patch: &Patch{
				ContentTypes: mediatypes.Types{mediatypes.MergePatchJSON},
			},
		},
	)
	if err != nil {
		t.Fatalf("NewMetaPath(item) failed: %v", err)
	}

	gotParams := itemMeta.PathParams()
	if len(gotParams) != 1 || gotParams[idParam].Type != schema.String {
		t.Fatalf("PathParams() = %#v, want id string schema", gotParams)
	}
	gotParams[httpath.MustPathParam("extra")] = schema.New(schema.Integer)
	if len(itemMeta.PathParams()) != 1 {
		t.Fatalf("mutating PathParams() return value mutated Path")
	}

	links := itemMeta.Links()
	if links[0].Rel() != weblinking.Up {
		t.Errorf("links[0].Rel() = %q, want %q", links[0].Rel(), weblinking.Up)
	}
	if desc := links[0].Description(language.English); desc != "Back to items" {
		t.Errorf("links[0].Description() = %q, want %q", desc, "Back to items")
	}
	if desc := links[1].Description(language.English); desc != "" {
		t.Errorf("links[1].Description() = %q, want empty", desc)
	}

	itemsMeta, err := NewMetaPath(
		itemsPath,
		nil,
		constText("Items"),
		constText("Items desc"),
		testGetHTML(),
		nil,
		MetaPathConfig{
			Post: &Post{
				Requests: map[mediatypes.Type]schema.RootFunc{
					mediatypes.MultipartForm: postSchema,
				},
			},
		},
	)
	if err != nil {
		t.Fatalf("NewMetaPath(items) failed: %v", err)
	}
	rootMeta := mustNewMetaPath(t, rootPath, nil, "Home", nil, MetaPathConfig{})

	m := Meta{
		itemPat:   itemMeta,
		rootPath:  rootMeta,
		itemsPath: itemsMeta,
	}

	sorted := m.SortedPatterns()
	gotOrder := make([]string, 0, len(sorted))
	for _, p := range sorted {
		gotOrder = append(gotOrder, p.String())
	}
	wantOrder := []string{"/", "/items", "/items/{id}"}
	if !slices.Equal(gotOrder, wantOrder) {
		t.Errorf("SortedPatterns() = %v, want %v", gotOrder, wantOrder)
	}

	var schemaIDs []string
	for fn := range m.Schemas() {
		schemaIDs = append(schemaIDs, fn(language.English).ID.String())
	}
	slices.Sort(schemaIDs)
	wantIDs := []string{
		"/docs/schemas/items/create",
		"/docs/schemas/items/item",
		"/docs/schemas/items/item/merge-patch",
	}
	if !slices.Equal(schemaIDs, wantIDs) {
		t.Errorf("Schemas() IDs = %v, want %v", schemaIDs, wantIDs)
	}
}
