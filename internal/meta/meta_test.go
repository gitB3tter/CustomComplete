package meta

import (
	"customcomplete/internal/httpath"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/schema"
	"customcomplete/internal/weblinking"
	"net/http"
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/language"
)

func mustNewResource(t *testing.T, pat httpath.Pattern, pathParams map[httpath.PathParam]schema.Schema, title string, links Links, cfg ResourceConfig) *Resource {
	t.Helper()
	if cfg.DocPath.IsZero() {
		cfg.DocPath = httpath.MustPath("/docs").Join(strings.ToLower(strings.ReplaceAll(title, " ", "-")))
	}
	if (cfg.Post != nil || cfg.Patch != nil || cfg.Put != nil) && cfg.ModifiedSuccess == nil {
		cfg.ModifiedSuccess = constText(title + " modified")
	}
	if cfg.Delete != nil && cfg.Delete.Success == nil {
		cfg.Delete.Success = constText(title + " deleted")
	}
	mp, err := NewResource(pat, pathParams, constText(title), constText(title+" desc"), testGetHTML(), links, cfg)
	if err != nil {
		t.Fatalf("NewResource(%s) failed: %v", pat, err)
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

		m1 := Resources{
			itemsPath: mustNewResource(t, itemsPath, nil, "Items", Links{
				NewMetaLink(weblinking.Item, itemPat, constText("Item")),
				NewMetaLink(weblinking.ServiceDoc, docsPath, constText("Docs")),
			}, ResourceConfig{
				Post: &Post{
					Requests:       map[mediatypes.Type]schema.RootFunc{mediatypes.URLEncoded: nil},
					MaxContentSize: 1024,
					Resource:       itemPat,
				},
			}),
		}
		m2 := Resources{
			itemPat: mustNewResource(t, itemPat, idParam, "Item", Links{
				NewMetaLink(weblinking.Up, itemsPath, constText("Items")),
			}, ResourceConfig{
				Delete: &Delete{Fallback: deletePat, Redirect: itemsPath},
			}),
			deletePat: mustNewResource(t, deletePat, idParam, "Delete Item", Links{
				NewMetaLink(weblinking.Up, itemPat, constText("Item")),
			}, ResourceConfig{}),
			docsPath: mustNewResource(t, docsPath, nil, "Docs", nil, ResourceConfig{}),
		}

		merged, err := MergeMeta(Config{}, m1, m2)
		if err != nil {
			t.Fatalf("MergeMeta returned unexpected error: %v", err)
		}
		if len(merged.SortedPatterns()) != 4 {
			t.Fatalf("len(SortedPatterns) = %d, want 4", len(merged.SortedPatterns()))
		}
	})

	t.Run("accepts external path link without matching Resource", func(t *testing.T) {
		rootPath := httpath.MustPath("/")
		docsPath := httpath.MustPath("/docs")
		specsPath := httpath.MustPath("/docs/specs")

		rootRes := mustNewResource(t, rootPath, nil, "Home", Links{
			NewPathLink(weblinking.ServiceDoc, docsPath, constText("Documentation"), constText("Docs desc")),
			NewPathLink(weblinking.ServiceDesc, specsPath, constText("OpenAPI"), constText("Spec desc")).WithType(mediatypes.OpenAPIJSON),
		}, ResourceConfig{})

		merged, err := MergeMeta(Config{RootPath: rootPath, SpecsPath: specsPath}, Resources{rootPath: rootRes})
		if err != nil {
			t.Fatalf("MergeMeta returned unexpected error: %v", err)
		}
		if len(merged.SortedPatterns()) != 1 {
			t.Fatalf("len(SortedPatterns) = %d, want 1", len(merged.SortedPatterns()))
		}
	})

	t.Run("rejects duplicate identical pattern without panicking", func(t *testing.T) {
		p := httpath.MustPath("/dup")
		m1 := Resources{p: mustNewResource(t, p, nil, "Dup1", nil, ResourceConfig{})}
		m2 := Resources{p: mustNewResource(t, p, nil, "Dup2", nil, ResourceConfig{})}

		if _, err := MergeMeta(Config{}, m1, m2); err == nil {
			t.Fatal("MergeMeta expected error on duplicate pattern, got nil")
		}
	})

	t.Run("rejects nil *Resource entry", func(t *testing.T) {
		p := httpath.MustPath("/nil")
		m := Resources{p: nil}

		_, err := MergeMeta(Config{}, m)
		if err == nil {
			t.Fatal("MergeMeta expected error on nil *Resource entry, got nil")
		}
		if !strings.Contains(err.Error(), "/nil") {
			t.Errorf("error %q should mention /nil", err)
		}
	})

	t.Run("Parent and rootLink ignore nil *Resource entries from NewMeta", func(t *testing.T) {
		rootPath := httpath.MustPath("/")
		childPath := httpath.MustPath("/child")
		child := mustNewResource(t, childPath, nil, "Child", Links{
			NewMetaLink(weblinking.Up, rootPath, constText("Home")),
		}, ResourceConfig{})

		m := NewMeta(Config{RootPath: rootPath}, Resources{
			rootPath:  nil,
			childPath: child,
		})
		if parent, _, ok := m.Parent(child); ok || parent != nil {
			t.Fatalf("Parent = (%v, %v), want (nil, false)", parent, ok)
		}
		if link := m.rootLink(language.English); link.Target() != "/" {
			t.Fatalf("rootLink target = %q, want /", link.Target())
		}
	})

	t.Run("rejects missing Post.Resource", func(t *testing.T) {
		p := httpath.MustPath("/items")
		missing := httpath.MustPathTemplate("/items/{id}")
		m := Resources{
			p: mustNewResource(t, p, nil, "Items", nil, ResourceConfig{
				Post: &Post{
					Requests:       map[mediatypes.Type]schema.RootFunc{mediatypes.URLEncoded: nil},
					MaxContentSize: 1024,
					Resource:       missing,
				},
			}),
		}

		if _, err := MergeMeta(Config{}, m); err == nil {
			t.Fatal("MergeMeta expected error for missing Post.Resource, got nil")
		}
	})

	t.Run("rejects missing Delete.Fallback", func(t *testing.T) {
		itemsPath := httpath.MustPath("/items")
		itemPat := httpath.MustPathTemplate("/items/{id}")
		missingFallback := httpath.MustPathTemplate("/items/{id}/delete")
		m := Resources{
			itemsPath: mustNewResource(t, itemsPath, nil, "Items", nil, ResourceConfig{}),
			itemPat: mustNewResource(t, itemPat, idParam, "Item", nil, ResourceConfig{
				Delete: &Delete{Fallback: missingFallback, Redirect: itemsPath},
			}),
		}

		_, err := MergeMeta(Config{}, m)
		if err == nil {
			t.Fatal("MergeMeta expected error for missing Delete.Fallback, got nil")
		}
		if !strings.Contains(err.Error(), "DELETE fallback") {
			t.Errorf("MergeMeta error = %q, want mention of DELETE fallback", err)
		}
	})

	t.Run("rejects missing parameterized MetaLink", func(t *testing.T) {
		itemsPath := httpath.MustPath("/items")
		missingItem := httpath.MustPathTemplate("/items/{id}")
		m := Resources{
			itemsPath: mustNewResource(t, itemsPath, nil, "Items", Links{
				NewMetaLink(weblinking.Item, missingItem, constText("Item")),
			}, ResourceConfig{}),
		}

		if _, err := MergeMeta(Config{}, m); err == nil {
			t.Fatal("MergeMeta expected error for missing parameterized MetaLink, got nil")
		}
	})

	t.Run("rejects missing static MetaLink", func(t *testing.T) {
		itemsPath := httpath.MustPath("/items")
		missingDocs := httpath.MustPath("/docs")
		m := Resources{
			itemsPath: mustNewResource(t, itemsPath, nil, "Items", Links{
				NewMetaLink(weblinking.ServiceDoc, missingDocs, constText("Docs")),
			}, ResourceConfig{}),
		}

		if _, err := MergeMeta(Config{}, m); err == nil {
			t.Fatal("MergeMeta expected error for missing static MetaLink, got nil")
		}
	})
}

func TestMetaSchemas(t *testing.T) {
	idParam := httpath.MustPathParam("id")
	params := map[httpath.PathParam]schema.Schema{
		idParam: schema.New(schema.String),
	}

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

	itemMeta, err := NewResource(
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
		nil,
		ResourceConfig{
			DocPath:         httpath.MustPath("/docs/item"),
			ModifiedSuccess: constText("Item modified"),
			Patch: &Patch{
				ContentTypes:   mediatypes.Types{mediatypes.MergePatchJSON},
				MaxContentSize: 1024,
			},
		},
	)
	if err != nil {
		t.Fatalf("NewResource(item) failed: %v", err)
	}

	itemsMeta, err := NewResource(
		itemsPath,
		nil,
		constText("Items"),
		constText("Items desc"),
		testGetHTML(),
		nil,
		ResourceConfig{
			DocPath:         httpath.MustPath("/docs/items"),
			ModifiedSuccess: constText("Items modified"),
			Post: &Post{
				Requests: map[mediatypes.Type]schema.RootFunc{
					mediatypes.MultipartForm: postSchema,
				},
				MaxContentSize: 1024,
			},
		},
	)
	if err != nil {
		t.Fatalf("NewResource(items) failed: %v", err)
	}

	m := NewMeta(Config{}, Resources{
		itemPat:   itemMeta,
		itemsPath: itemsMeta,
	})

	var schemaIDs []string
	for _, fn := range m.Schemas() {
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

func TestGetQueryParamsAndExtraResponses(t *testing.T) {
	itemsPath := httpath.MustPath("/items")

	t.Run("rejects empty query param name", func(t *testing.T) {
		_, err := NewResource(
			itemsPath,
			nil,
			constText("Items"),
			constText("Items desc"),
			Get{
				Responses:   Responses{{Type: mediatypes.HTML}},
				QueryParams: []QueryParam{{Name: "", Schema: schema.New(schema.String)}},
			},
			nil,
			ResourceConfig{DocPath: httpath.MustPath("/docs/items")},
		)
		if err == nil {
			t.Fatal("expected error for empty query param name, got nil")
		}
	})

	t.Run("rejects duplicate query param name", func(t *testing.T) {
		_, err := NewResource(
			itemsPath,
			nil,
			constText("Items"),
			constText("Items desc"),
			Get{
				Responses: Responses{{Type: mediatypes.HTML}},
				QueryParams: []QueryParam{
					{Name: "limit", Schema: schema.New(schema.Integer), Description: constText("Limit")},
					{Name: "limit", Schema: schema.New(schema.Integer), Description: constText("Limit")},
				},
			},
			nil,
			ResourceConfig{DocPath: httpath.MustPath("/docs/items")},
		)
		if err == nil {
			t.Fatal("expected error for duplicate query param name, got nil")
		}
	})

	problemPath := httpath.MustPath("/docs/problems/errors")

	t.Run("rejects invalid Get.Errors entries", func(t *testing.T) {
		cases := []struct {
			name   string
			errors map[int]Error
		}{
			{
				name: "non-4xx/5xx status",
				errors: map[int]Error{
					http.StatusOK: {Schema: problemPath, Description: constText("OK")},
				},
			},
			{
				name: "status >= 600",
				errors: map[int]Error{
					600: {Schema: problemPath, Description: constText("Invalid")},
				},
			},
			{
				name: "zero schema path",
				errors: map[int]Error{
					http.StatusConflict: {Description: constText("Conflict")},
				},
			},
			{
				name: "nil description",
				errors: map[int]Error{
					http.StatusConflict: {Schema: problemPath},
				},
			},
			{
				name: "empty description",
				errors: map[int]Error{
					http.StatusConflict: {Schema: problemPath, Description: constText("")},
				},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := NewResource(
					itemsPath,
					nil,
					constText("Items"),
					constText("Items desc"),
					Get{
						Responses: Responses{{Type: mediatypes.HTML}},
						Errors:    tc.errors,
					},
					nil,
					ResourceConfig{DocPath: httpath.MustPath("/docs/items")},
				)
				if err == nil {
					t.Fatalf("expected error for %s, got nil", tc.name)
				}
			})
		}
	})

	t.Run("accepts valid Get.Errors entry and clones map", func(t *testing.T) {
		in := map[int]Error{
			http.StatusConflict: {Schema: problemPath, Description: constText("Conflict")},
		}
		res, err := NewResource(
			itemsPath,
			nil,
			constText("Items"),
			constText("Items desc"),
			Get{
				Responses: Responses{{Type: mediatypes.HTML}},
				Errors:    in,
			},
			nil,
			ResourceConfig{DocPath: httpath.MustPath("/docs/items")},
		)
		if err != nil {
			t.Fatalf("NewResource returned unexpected error: %v", err)
		}
		in[http.StatusBadRequest] = Error{Schema: problemPath, Description: constText("Bad")}
		if _, leaked := res.Get().Errors[http.StatusBadRequest]; leaked {
			t.Errorf("mutating caller Errors map leaked into Resource")
		}
	})
}

func TestMetaParent(t *testing.T) {
	rootPath := httpath.MustPath("/")
	itemsPath := httpath.MustPath("/items")
	itemPat := httpath.MustPathTemplate("/items/{id}")
	editPat := httpath.MustPathTemplate("/items/{id}/edit")
	otherPath := httpath.MustPath("/other")
	idParam := map[httpath.PathParam]schema.Schema{"id": schema.New(schema.String)}

	rootRes := mustNewResource(t, rootPath, nil, "Home", Links{
		NewMetaLink(weblinking.Up, itemsPath, constText("Should be ignored on root")),
	}, ResourceConfig{})
	itemsRes := mustNewResource(t, itemsPath, nil, "Items", Links{
		NewMetaLink(weblinking.Item, itemPat, constText("Item")),
		NewMetaLink(weblinking.Up, rootPath, constText("Home")),
	}, ResourceConfig{})
	itemRes := mustNewResource(t, itemPat, idParam, "Item", Links{
		NewMetaLink(weblinking.Collection, itemsPath, constText("Items")),
	}, ResourceConfig{})
	editRes := mustNewResource(t, editPat, idParam, "Edit", Links{
		NewMetaLink(weblinking.About, itemPat, constText("Item")),
	}, ResourceConfig{})
	orphanRes := mustNewResource(t, otherPath, nil, "Other", Links{
		NewMetaLink(weblinking.Related, itemsPath, constText("Related")),
		NewMetaLink(weblinking.Up, httpath.MustPath("/missing"), constText("Missing")),
	}, ResourceConfig{})

	m := NewMeta(Config{RootPath: rootPath}, Resources{
		rootPath:  rootRes,
		itemsPath: itemsRes,
		itemPat:   itemRes,
		editPat:   editRes,
		otherPath: orphanRes,
	})

	if parent, rel, ok := m.Parent(nil); ok || parent != nil || rel != "" {
		t.Errorf("Parent(nil) = (%v, %q, %v), want (nil, \"\", false)", parent, rel, ok)
	}
	if parent, rel, ok := m.Parent(rootRes); ok || parent != nil || rel != "" {
		t.Errorf("Parent(root) = (%v, %q, %v), want (nil, \"\", false)", parent, rel, ok)
	}
	if parent, rel, ok := m.Parent(itemsRes); !ok || parent != rootRes || rel != weblinking.Up {
		t.Errorf("Parent(items) = (%v, %q, %v), want (root, Up, true)", parent, rel, ok)
	}
	if parent, rel, ok := m.Parent(itemRes); !ok || parent != itemsRes || rel != weblinking.Collection {
		t.Errorf("Parent(item) = (%v, %q, %v), want (items, Collection, true)", parent, rel, ok)
	}
	if parent, rel, ok := m.Parent(editRes); !ok || parent != itemRes || rel != weblinking.About {
		t.Errorf("Parent(edit) = (%v, %q, %v), want (item, About, true)", parent, rel, ok)
	}
	if parent, rel, ok := m.Parent(orphanRes); ok || parent != nil || rel != "" {
		t.Errorf("Parent(orphan) = (%v, %q, %v), want (nil, \"\", false)", parent, rel, ok)
	}
}

func TestMergeMeta_QueryParamAcceptsAndSelfQueryLinks(t *testing.T) {
	itemPat := httpath.MustPathTemplate("/texts/{textID}")
	otherPat := httpath.MustPathTemplate("/other/{id}")
	searchPat := httpath.MustPath("/suggestions")
	idParams := map[httpath.PathParam]schema.Schema{"textID": schema.New(schema.String)}
	otherParams := map[httpath.PathParam]schema.Schema{"id": schema.New(schema.String)}

	searchGet := func(accepts ...httpath.Pattern) Get {
		return Get{
			Responses: metaResponsesHTML(),
			QueryParams: []QueryParam{
				{
					Name:        "source",
					Schema:      schema.From(httpath.Path{}),
					Description: constText("Filter by source"),
					Accepts:     accepts,
				},
			},
		}
	}

	t.Run("valid two-way match succeeds", func(t *testing.T) {
		itemRes := mustNewResource(t, itemPat, idParams, "Item", Links{
			NewMetaLink(weblinking.Search, searchPat, constText("Search")).WithSelfAsQuery("source").Conditional(),
		}, ResourceConfig{DocPath: httpath.MustPath("/docs/item")})

		searchRes, err := NewResource(searchPat, nil, constText("Search"), constText("Search desc"), searchGet(itemPat), nil, ResourceConfig{
			DocPath: httpath.MustPath("/docs/search"),
		})
		if err != nil {
			t.Fatalf("NewResource(search): %v", err)
		}

		if _, err := MergeMeta(Config{}, Resources{itemPat: itemRes, searchPat: searchRes}); err != nil {
			t.Fatalf("MergeMeta returned unexpected error: %v", err)
		}
	})

	t.Run("rejects non-uri-reference QueryParam.Accepts in NewResource", func(t *testing.T) {
		_, err := NewResource(searchPat, nil, constText("Search"), constText("Search desc"), Get{
			Responses: metaResponsesHTML(),
			QueryParams: []QueryParam{
				{
					Name:        "source",
					Schema:      schema.New(schema.String),
					Description: constText("Filter"),
					Accepts:     []httpath.Pattern{itemPat},
				},
			},
		}, nil, ResourceConfig{DocPath: httpath.MustPath("/docs/search")})
		if err == nil {
			t.Fatal("expected error for non-uri-reference Accepts, got nil")
		}
	})

	t.Run("rejects unknown QueryParam.Accepts target", func(t *testing.T) {
		searchRes, err := NewResource(searchPat, nil, constText("Search"), constText("Search desc"), searchGet(itemPat), nil, ResourceConfig{
			DocPath: httpath.MustPath("/docs/search"),
		})
		if err != nil {
			t.Fatalf("NewResource(search): %v", err)
		}
		if _, err := MergeMeta(Config{}, Resources{searchPat: searchRes}); err == nil {
			t.Fatal("expected error for unknown QueryParam.Accepts target, got nil")
		}
	})

	t.Run("rejects unknown selfQueryParam on target", func(t *testing.T) {
		itemRes := mustNewResource(t, itemPat, idParams, "Item", Links{
			NewMetaLink(weblinking.Search, searchPat, constText("Search")).WithSelfAsQuery("missing"),
		}, ResourceConfig{DocPath: httpath.MustPath("/docs/item")})
		searchRes, err := NewResource(searchPat, nil, constText("Search"), constText("Search desc"), searchGet(itemPat), nil, ResourceConfig{
			DocPath: httpath.MustPath("/docs/search"),
		})
		if err != nil {
			t.Fatalf("NewResource(search): %v", err)
		}
		if _, err := MergeMeta(Config{}, Resources{itemPat: itemRes, searchPat: searchRes}); err == nil {
			t.Fatal("expected error for unknown selfQueryParam, got nil")
		}
	})

	t.Run("rejects selfQueryParam when source pattern not in target Accepts", func(t *testing.T) {
		itemRes := mustNewResource(t, itemPat, idParams, "Item", nil, ResourceConfig{DocPath: httpath.MustPath("/docs/item")})
		otherRes := mustNewResource(t, otherPat, otherParams, "Other", Links{
			NewMetaLink(weblinking.Search, searchPat, constText("Search")).WithSelfAsQuery("source"),
		}, ResourceConfig{DocPath: httpath.MustPath("/docs/other")})
		searchRes, err := NewResource(searchPat, nil, constText("Search"), constText("Search desc"), searchGet(itemPat), nil, ResourceConfig{
			DocPath: httpath.MustPath("/docs/search"),
		})
		if err != nil {
			t.Fatalf("NewResource(search): %v", err)
		}
		if _, err := MergeMeta(Config{}, Resources{itemPat: itemRes, otherPat: otherRes, searchPat: searchRes}); err == nil {
			t.Fatal("expected error when selfQueryParam source not in target Accepts, got nil")
		}
	})
}

func metaResponsesHTML() Responses {
	return Responses{{Type: mediatypes.HTML}}
}

func TestNewResource_IntegerQueryParamDefaultValidation(t *testing.T) {
	itemsPath := httpath.MustPath("/items")

	cases := []struct {
		name    string
		schema  schema.Schema
		wantErr bool
	}{
		{
			name:    "accepts int64 default within bounds",
			schema:  schema.New(schema.Integer).WithMinimum(1).WithMaximum(100).WithDefault(int64(5)),
			wantErr: false,
		},
		{
			name:    "rejects untyped int default",
			schema:  schema.New(schema.Integer).WithMinimum(1).WithMaximum(100).WithDefault(5),
			wantErr: true,
		},
		{
			name:    "rejects string default",
			schema:  schema.New(schema.Integer).WithMinimum(1).WithMaximum(100).WithDefault("5"),
			wantErr: true,
		},
		{
			name:    "rejects default below minimum",
			schema:  schema.New(schema.Integer).WithMinimum(1).WithMaximum(100).WithDefault(int64(0)),
			wantErr: true,
		},
		{
			name:    "rejects default above maximum",
			schema:  schema.New(schema.Integer).WithMinimum(1).WithMaximum(100).WithDefault(int64(101)),
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewResource(
				itemsPath,
				nil,
				constText("Items"),
				constText("Items desc"),
				Get{
					Responses: metaResponsesHTML(),
					QueryParams: []QueryParam{
						{Name: "limit", Schema: tc.schema, Description: constText("Limit")},
					},
				},
				nil,
				ResourceConfig{DocPath: httpath.MustPath("/docs/items")},
			)
			if tc.wantErr && err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error for %s: %v", tc.name, err)
			}
		})
	}
}

func TestNewResource_RejectsZeroMediaType(t *testing.T) {
	itemsPath := httpath.MustPath("/items")
	_, err := NewResource(
		itemsPath,
		nil,
		constText("Items"),
		constText("Items desc"),
		Get{Responses: Responses{{Type: mediatypes.Type{}}}},
		nil,
		ResourceConfig{DocPath: httpath.MustPath("/docs/items")},
	)
	if err == nil {
		t.Fatal("NewResource expected error for zero media type, got nil")
	}
}

func TestNewResource_DoesNotMutatePostConfig(t *testing.T) {
	itemsPath := httpath.MustPath("/items")
	postCfg := &Post{
		Requests:       map[mediatypes.Type]schema.RootFunc{mediatypes.URLEncoded: nil},
		MaxContentSize: 256,
		Preferences:    Preferences{ReturnMinimal},
	}

	res, err := NewResource(
		itemsPath,
		nil,
		constText("Items"),
		constText("Items desc"),
		testGetHTML(),
		nil,
		ResourceConfig{
			DocPath:         httpath.MustPath("/docs/items"),
			ModifiedSuccess: constText("OK"),
			Post:            postCfg,
		},
	)
	if err != nil {
		t.Fatalf("NewResource: %v", err)
	}
	if postCfg.SuccessStatus != 0 {
		t.Errorf("caller Post.SuccessStatus mutated to %d, want 0", postCfg.SuccessStatus)
	}
	if res.Post.SuccessStatus != http.StatusOK {
		t.Errorf("res.Post.SuccessStatus = %d, want %d", res.Post.SuccessStatus, http.StatusOK)
	}

	postCfg.Preferences[0] = ReturnRepresentation
	if res.Post.Preferences[0] != ReturnMinimal {
		t.Errorf("res.Post.Preferences aliased caller slice: got %q, want %q", res.Post.Preferences[0], ReturnMinimal)
	}
}

func TestNewResource_ExternalPathLinkValidation(t *testing.T) {
	rootPat := httpath.MustPath("/")
	docsPat := httpath.MustPath("/docs")
	docCfg := ResourceConfig{DocPath: httpath.MustPath("/docs/home")}

	cases := []struct {
		name string
		link Link
	}{
		{
			name: "zero path",
			link: NewPathLink(weblinking.ServiceDoc, httpath.Path{}, constText("Docs"), constText("Docs desc")),
		},
		{
			name: "nil title",
			link: NewPathLink(weblinking.ServiceDoc, docsPat, nil, constText("Docs desc")),
		},
		{
			name: "empty title",
			link: NewPathLink(weblinking.ServiceDoc, docsPat, constText(""), constText("Docs desc")),
		},
		{
			name: "selfQueryParam rejected",
			link: NewPathLink(weblinking.ServiceDoc, docsPat, constText("Docs"), nil).WithSelfAsQuery("source"),
		},
		{
			name: "conditional rejected",
			link: NewPathLink(weblinking.ServiceDoc, docsPat, constText("Docs"), nil).Conditional(),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewResource(rootPat, nil, constText("Home"), constText("Home desc"), testGetHTML(), Links{tc.link}, docCfg); err == nil {
				t.Fatalf("NewResource expected error for external link (%s), got nil", tc.name)
			}
		})
	}
}
