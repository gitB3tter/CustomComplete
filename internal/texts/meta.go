package texts

import (
	"customcomplete/internal/catalog"
	"customcomplete/internal/constraints"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"customcomplete/internal/transport"
	"customcomplete/internal/weblinking"
	"errors"
	"net/http"

	"golang.org/x/text/language"
)

func Meta() (meta.Meta, error) {

	collectionDocPath := routes.DocsPath.Join("texts")

	itemPathParams := map[httpath.PathParam]schema.Schema{
		textID: new(catalog.DocumentID).Schema(),
	}

	T := i18n.T

	var errs []error
	out := make(meta.Meta)
	add := func(mp *meta.Path, err error) {
		if err != nil {
			errs = append(errs, err)
			return
		}
		out[mp.Pattern()] = mp
	}

	add(
		meta.NewMetaPath(
			CollectionPath,
			nil,
			T(i18n.NavigationTextsCollection),
			T(i18n.TextsCollectionMetaDescription),
			meta.Get{
				Responses: meta.Responses{
					{Type: mediatypes.HTML, ConsumesCookie: true},
					{Type: mediatypes.LinksetJSON},
					{Type: mediatypes.Linkset},
				},
				CacheControl: meta.CacheNoCache,
			},
			meta.Links{
				meta.NewMetaLink(
					weblinking.Up,
					routes.RootPath,
					T(i18n.DocsDocHomeDescription),
				),
				meta.NewMetaLink(
					weblinking.CreateForm,
					CreateFormPath,
					T(i18n.DocsDocTextsCreateFormRel),
				),
				meta.NewMetaLink(
					weblinking.Item,
					ItemPathPattern,
					T(i18n.DocsDocTextsCollectionRelItem),
				),
			},
			meta.MetaPathConfig{
				DocPath:  collectionDocPath,
				SpecPath: routes.DocsSpecsPath,
				Post: &meta.Post{
					Requests: map[mediatypes.Type]schema.RootFunc{
						mediatypes.MultipartForm: createSchema,
					},
					MaxContentSize: maxPayloadSize,
					Preferences: meta.Preferences{
						meta.ReturnMinimal,
						meta.ReturnRepresentation,
					},
					SuccessStatus: http.StatusCreated,
					Resource:      ItemPathPattern,
				},
			},
		),
	)
	add(
		meta.NewMetaPath(
			CreateFormPath,
			nil,
			T(i18n.NavigationTextsCreateForm),
			T(i18n.TextsCreateFormMetaDescription),
			meta.Get{
				Responses:    meta.Responses{{Type: mediatypes.HTML}},
				CacheControl: meta.CacheNoCache,
			},
			meta.Links{
				meta.NewMetaLink(
					weblinking.Up,
					CollectionPath,
					T(i18n.DocsDocTextsCreateFormRelCollection),
				),
				meta.NewMetaLink(
					weblinking.Collection,
					CollectionPath,
					T(i18n.DocsDocTextsCreateFormRelCollection),
				),
			},
			meta.MetaPathConfig{
				DocPath:  collectionDocPath.Join("create-form"),
				SpecPath: routes.DocsSpecsPath,
			},
		),
	)
	add(
		meta.NewMetaPath(
			ItemPathPattern,
			itemPathParams,
			T(i18n.NavigationTextsItem),
			T(i18n.TextsItemDescription),
			meta.Get{
				Responses: meta.Responses{
					{Type: mediatypes.HTML, ConsumesCookie: true},
					{Type: mediatypes.JSON, Schema: ItemSchema},
				},
				CacheControl: meta.CacheNoCache,
			},
			meta.Links{
				meta.NewMetaLink(
					weblinking.Up,
					CollectionPath,
					T(i18n.DocsDocTextsItemRelCollection),
				),
				meta.NewMetaLink(
					weblinking.Collection,
					CollectionPath,
					T(i18n.DocsDocTextsItemRelCollection),
				),
				meta.NewMetaLink(
					weblinking.Enclosure,
					FilePathPattern,
					T(i18n.DocsDocTextsItemRelEnclosure),
				),
				meta.NewMetaLink(
					weblinking.EditMedia,
					FilePathPattern,
					T(i18n.DocsDocTextsItemRelEnclosure),
				),
				meta.NewMetaLink(
					weblinking.Status,
					StatusPathPattern,
					T(i18n.DocsDocTextsItemRelStatus),
				),
				meta.NewMetaLink(
					weblinking.EditForm,
					EditFormPathPattern,
					T(i18n.DocsDocTextsItemRelEditForm),
				),
				meta.NewMetaLink(
					weblinking.DeleteForm,
					DeleteFormPathPattern,
					T(i18n.DocsDocTextsItemRelDeleteForm),
				),
			},
			meta.MetaPathConfig{
				DocPath:  collectionDocPath.Join("item"),
				SpecPath: routes.DocsSpecsPath,
				Post: &meta.Post{
					Requests: map[mediatypes.Type]schema.RootFunc{
						mediatypes.MultipartForm: updateSchema,
					},
					MaxContentSize: maxPayloadSize,
					Preferences: meta.Preferences{
						meta.ReturnMinimal,
						meta.ReturnRepresentation,
					},
					SuccessStatus: http.StatusOK,
				},
				Patch: &meta.Patch{
					ContentTypes:   mediatypes.Types{mediatypes.MergePatchJSON},
					MaxContentSize: transport.MB(1),
					Preferences: meta.Preferences{
						meta.ReturnMinimal,
						meta.ReturnRepresentation,
						meta.HandlingLenient,
						meta.HandlingStrict,
					},
				},
				Delete: &meta.Delete{
					Fallback: DeleteFormPathPattern,
					Redirect: CollectionPath,
				},
			},
		),
	)
	add(
		meta.NewMetaPath(
			EditFormPathPattern,
			itemPathParams,
			T(i18n.NavigationDocsTextsEditForm),
			T(i18n.TextsEditFormDescription),
			meta.Get{
				Responses:    meta.Responses{{Type: mediatypes.HTML}},
				CacheControl: meta.CacheNoCache,
			},
			meta.Links{
				meta.NewMetaLink(
					weblinking.About,
					ItemPathPattern,
					T(i18n.DocsDocTextsEditFormRelItem),
				),
				meta.NewMetaLink(
					weblinking.Up,
					ItemPathPattern,
					T(i18n.DocsDocTextsEditFormRelItem),
				),
			},
			meta.MetaPathConfig{
				DocPath:  collectionDocPath.Join("edit-form"),
				SpecPath: routes.DocsSpecsPath,
			},
		),
	)
	add(
		meta.NewMetaPath(
			DeleteFormPathPattern,
			itemPathParams,
			T(i18n.NavigationDocsTextsDeleteForm),
			T(i18n.TextsDeleteFormDescription),
			meta.Get{
				Responses:    meta.Responses{{Type: mediatypes.HTML}},
				CacheControl: meta.CacheNoCache,
			},
			meta.Links{
				meta.NewMetaLink(
					weblinking.About,
					ItemPathPattern,
					T(i18n.DocsDocTextsDeleteFormRelItem),
				),
				meta.NewMetaLink(
					weblinking.Up,
					ItemPathPattern,
					T(i18n.DocsDocTextsDeleteFormRelItem),
				),
			},
			meta.MetaPathConfig{
				DocPath:  collectionDocPath.Join("delete-form"),
				SpecPath: routes.DocsSpecsPath,
				Post: &meta.Post{
					Requests: map[mediatypes.Type]schema.RootFunc{
						mediatypes.URLEncoded: nil,
					},
					MaxContentSize: 256,
					SuccessStatus:  http.StatusNoContent,
					Resource:       ItemPathPattern,
				},
			},
		),
	)
	add(
		meta.NewMetaPath(
			FilePathPattern,
			itemPathParams,
			T(i18n.TextsFieldFile),
			T(i18n.TextsFileDescription),
			meta.Get{
				Responses: meta.Responses{
					{
						Type: mediatypes.TextPlain,
						Schema: func(langTag language.Tag) schema.Root {
							return schema.NewRootFrom(FileSchemaPath, fileSchema(langTag))
						},
					},
				},
				CacheControl: meta.CacheNoCache,
			},
			meta.Links{
				meta.NewMetaLink(
					weblinking.Up,
					ItemPathPattern,
					T(i18n.DocsDocTextsEnclosureRelItem),
				),
			},
			meta.MetaPathConfig{
				DocPath:  collectionDocPath.Join("file"),
				SpecPath: routes.DocsSpecsPath,
				Put: &meta.Put{
					MaxContentSize: constraints.MaxFileSize, // or + small buffer
				},
			},
		),
	)
	add(
		meta.NewMetaPath(
			StatusPathPattern,
			itemPathParams,
			T(i18n.NavigationTextsStatus),
			T(i18n.TextsStatusDescription),
			meta.Get{
				Responses: meta.Responses{
					{Type: mediatypes.TextEventStream, CacheControl: meta.CacheNoCache},
					{Type: mediatypes.HTML},
					{Type: mediatypes.JSON, Schema: StatusSchema},
				},
				CacheControl: meta.CacheNoStore,
			},
			meta.Links{
				meta.NewMetaLink(
					weblinking.About,
					ItemPathPattern,
					T(i18n.DocsDocTextsStatusRelItem),
				),
				meta.NewMetaLink(
					weblinking.Up,
					ItemPathPattern,
					T(i18n.DocsDocTextsStatusRelItem),
				),
			},
			meta.MetaPathConfig{
				DocPath:  collectionDocPath.Join("status"),
				SpecPath: routes.DocsSpecsPath,
			},
		),
	)
	return out, errors.Join(errs...)
}
