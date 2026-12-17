package texts

import (
	"customcomplete/internal/cache"
	"customcomplete/internal/catalog"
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

func Meta() (meta.Resources, error) {

	collectionDocPath := routes.DocsPath.Join("texts")

	itemPathParams := map[httpath.PathParam]schema.Schema{
		textID: new(catalog.DocumentID).Schema(),
	}

	T := i18n.T

	var errs []error
	out := make(meta.Resources)
	add := func(mp *meta.Resource, err error) {
		if err != nil {
			errs = append(errs, err)
			return
		}
		out[mp.Pattern()] = mp
	}

	add(
		meta.NewResource(
			CollectionPath,
			nil,
			T(i18n.NavigationTextsCollection),
			T(i18n.TextsCollectionMetaDescription),
			meta.Get{
				Responses: meta.Responses{
					{Type: mediatypes.HTML},
					{Type: mediatypes.LinksetJSON},
					{Type: mediatypes.Linkset},
				},
				CacheControl: cache.NoCache,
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
			meta.ResourceConfig{
				DocPath:         collectionDocPath,
				ModifiedSuccess: T(i18n.TextsCreateFlashSuccess),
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
		meta.NewResource(
			CreateFormPath,
			nil,
			T(i18n.NavigationTextsCreateForm),
			T(i18n.TextsCreateFormMetaDescription),
			meta.Get{
				Responses:    meta.Responses{{Type: mediatypes.HTML}},
				CacheControl: cache.NoCache,
				QueryParams: []meta.QueryParam{
					{
						Name:        "text",
						Schema:      schema.New(schema.String),
						Description: T(i18n.DocsQueryTextsCreateFormText),
					},
				},
			},
			meta.Links{
				meta.NewMetaLink(
					weblinking.Collection,
					CollectionPath,
					T(i18n.DocsDocTextsCreateFormRelCollection),
				),
			},
			meta.ResourceConfig{
				DocPath: collectionDocPath.Join("create-form"),
			},
		),
	)
	add(
		meta.NewResource(
			ItemPathPattern,
			itemPathParams,
			T(i18n.NavigationTextsItem),
			T(i18n.TextsItemDescription),
			meta.Get{
				Responses: meta.Responses{
					{Type: mediatypes.HTML},
					{Type: mediatypes.JSON, Schema: ItemSchema, EtagStrong: true},
				},
				CacheControl: cache.NoCache,
			},
			meta.Links{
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
				meta.NewMetaLink(
					weblinking.Search,
					routes.SuggestionsPath,
					T(i18n.DocsDocTextsItemRelSearch),
				).WithSelfAsQuery("source").Conditional(),
			},
			meta.ResourceConfig{
				DocPath:         collectionDocPath.Join("item"),
				ModifiedSuccess: T(i18n.TextsUpdateFlashSuccess),
				Post: &meta.Post{
					Requests: map[mediatypes.Type]schema.RootFunc{
						mediatypes.MultipartForm: updateSchema,
					},
					MaxContentSize: maxPayloadSize,
					Preferences: meta.Preferences{
						meta.ReturnMinimal,
						meta.ReturnRepresentation,
					},
					SuccessStatus:        http.StatusOK,
					PreconditionRequired: true,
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
					PreconditionRequired: true,
				},
				Delete: &meta.Delete{
					Fallback:             DeleteFormPathPattern,
					Redirect:             CollectionPath,
					PreconditionRequired: true,
					Success:              T(i18n.TextsDeleteSuccess),
				},
			},
		),
	)
	add(
		meta.NewResource(
			EditFormPathPattern,
			itemPathParams,
			T(i18n.NavigationDocsTextsEditForm),
			T(i18n.TextsEditFormDescription),
			meta.Get{
				Responses:    meta.Responses{{Type: mediatypes.HTML}},
				CacheControl: cache.NoCache,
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
			meta.ResourceConfig{
				DocPath: collectionDocPath.Join("edit-form"),
			},
		),
	)
	add(
		meta.NewResource(
			DeleteFormPathPattern,
			itemPathParams,
			T(i18n.NavigationDocsTextsDeleteForm),
			T(i18n.TextsDeleteFormDescription),
			meta.Get{
				Responses:    meta.Responses{{Type: mediatypes.HTML}},
				CacheControl: cache.NoCache,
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
			meta.ResourceConfig{
				DocPath:         collectionDocPath.Join("delete-form"),
				ModifiedSuccess: T(i18n.TextsDeleteSuccess),
				Post: &meta.Post{
					Requests: map[mediatypes.Type]schema.RootFunc{
						mediatypes.URLEncoded: nil,
					},
					MaxContentSize:       256,
					SuccessStatus:        http.StatusNoContent,
					Resource:             ItemPathPattern,
					PreconditionRequired: true,
				},
			},
		),
	)
	add(
		meta.NewResource(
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
						EtagStrong: true,
					},
				},
				CacheControl: cache.NoCache,
				QueryParams: []meta.QueryParam{
					{
						Name:        "download",
						Schema:      schema.New(schema.String),
						Description: T(i18n.DocsQueryTextsFileDownload),
					},
				},
			},
			meta.Links{
				meta.NewMetaLink(
					weblinking.Up,
					ItemPathPattern,
					T(i18n.DocsDocTextsEnclosureRelItem),
				),
			},
			meta.ResourceConfig{
				DocPath:         collectionDocPath.Join("file"),
				ModifiedSuccess: T(i18n.TextsUpdateFlashSuccess),
				Put: &meta.Put{
					PreconditionRequired: true,
				},
			},
		),
	)
	add(
		meta.NewResource(
			StatusPathPattern,
			itemPathParams,
			T(i18n.NavigationTextsStatus),
			T(i18n.TextsStatusDescription),
			meta.Get{
				Responses: meta.Responses{
					{Type: mediatypes.TextEventStream, CacheControl: cache.NoCache},
					{Type: mediatypes.HTML},
					{Type: mediatypes.JSON, Schema: StatusSchema},
				},
				CacheControl: cache.NoStore,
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
			meta.ResourceConfig{
				DocPath: collectionDocPath.Join("status"),
			},
		),
	)
	return out, errors.Join(errs...)
}
