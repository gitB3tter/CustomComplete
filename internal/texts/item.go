package texts

import (
	"customcomplete/internal/cache"
	"customcomplete/internal/catalog"
	"customcomplete/internal/constraints"
	"customcomplete/internal/i18n"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	_ "embed"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/conditional"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

var (
	//go:embed item.html
	templateItem    string
	ItemPathPattern routepath.Template = routes.TextsItemPattern
	ItemSchemaPath  routepath.Path     = schemaPath.MustJoin("item")
)

type itemData struct {
	Name     constraints.Label        `json:"name"`
	FileName constraints.SafeFilename `json:"filename"`
	FileSize int64                    `json:"filesize"`
	FileHash constraints.Sha256Hex    `json:"filehash"`
}

func newItemData(doc catalog.Document) itemData {
	return itemData{
		Name:     doc.Name,
		FileName: doc.Filename,
		FileSize: doc.Filesize,
		FileHash: doc.Hash,
	}
}

func ItemSchema(langTag language.Tag) schema.Root {
	return itemData{}.schema(langTag)
}

func (i itemData) schema(langTag language.Tag) schema.Root {
	T := i18n.Func(langTag)
	filecontentsSchema := new(catalog.SourceContents).Schema()
	return schema.NewRoot(
		ItemSchemaPath,
		map[string]schema.Schema{
			nameField:     nameSchema(langTag),
			filenameField: i.FileName.Schema(),
			"filesize": schema.From(i.FileSize).
				WithMaximum(filecontentsSchema.XConstraints.MaxBytes).
				WithMinimum(filecontentsSchema.XConstraints.MinBytes).
				AsReadOnly(),
			"filehash": i.FileHash.Schema().
				AsReadOnly(),
		},
	).WithTitle(T(i18n.NavigationTextsItem))
}

func (h *handler) initItem(base *ui.BaseTemplates) (err error) {
	h.itemTemplate, err = base.BuildHTML(deleteFormPartialTemplate, templateStatusPartialsHTML, templateItem)
	return
}

func itemParams(docID catalog.DocumentID) map[routepath.Param]string {
	return map[routepath.Param]string{
		textID: strconv.FormatInt(int64(docID), 10),
	}
}

func itemExpand(doc catalog.Document) map[routepath.Pattern][]meta.LinkExpand {
	return map[routepath.Pattern][]meta.LinkExpand{
		ItemPathPattern: {{Title: string(doc.Name)}},
	}
}

func itemLinksWithSearch(item meta.Instance, responseType mediatype.Type, langTag language.Tag, doc catalog.Document) weblinking.Links {
	if doc.Status == catalog.StatusComplete {
		return item.Links(responseType, map[routepath.Pattern][]meta.LinkExpand{
			routes.SuggestionsPath: {{Title: i18n.Translate(langTag, i18n.SuggestionsTitleFilteredTextID, doc.Name)}},
		})
	}
	return item.Links(responseType, nil)
}

func (h *handler) item(w http.ResponseWriter, r *http.Request) {
	langTag, responseType, escapeParent, proceed := transport.NegotiateMeta(w, r, h.meta, ItemPathPattern)
	if !proceed {
		return
	}

	docID, doc, proceed := h.getDocOrRespond(w, r, escapeParent)
	if !proceed {
		return
	}
	metaItem := h.meta.Must(ItemPathPattern, langTag, itemParams(docID))

	var (
		output         []byte
		notModified    bool
		err            error
		cookieConsumed bool
	)
	switch responseType {
	case mediatype.HTML:
		var banner ui.Banner
		var errsUI ui.Errors
		var flash flashName
		switch flash, cookieConsumed = consumeFlash(w, r, metaItem.Path(),
			flashDeleteNoPrecondition,
			flashDeletePreconditionFailed,
			flashCreated,
			flashUpdated,
		); flash {
		case flashDeleteNoPrecondition:
			errsUI = ui.Errors{{Message: i18n.Translate(langTag, i18n.TextsDeleteNoPrecondition)}}
		case flashDeletePreconditionFailed:
			errsUI = ui.Errors{{Message: i18n.Translate(langTag, i18n.TextsDeletePrecondition)}}
		case flashCreated:
			banner = ui.Banner{Kind: ui.BannerSuccess, Message: h.meta.MustResource(CollectionPath).ModifiedSuccess(langTag)}
		case flashUpdated:
			banner = ui.Banner{Kind: ui.BannerSuccess, Message: metaItem.ModifiedSuccess()}
		}
		if output, err = h.bufferItemHTML(langTag, docID, doc, errsUI, banner); err == nil && !cookieConsumed {
			etagWeak := conditional.WeakETagFromBytes(output)
			w.Header().Set("ETag", etagWeak.String())
			notModified = conditional.IfNoneMatch(r.Header.Values("If-None-Match"), etagWeak)
		}
	case mediatype.JSON:
		etagStrong := itemETagStrong(doc)
		notModified = conditional.IfNoneMatch(r.Header.Values("If-None-Match"), etagStrong)
		if notModified {
			w.Header().Set("ETag", etagStrong.String())
		} else if output, err = json.Marshal(newItemData(doc)); err == nil {
			w.Header().Set("ETag", etagStrong.String())
		}
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		transport.InternalError(w, r, err, metaItem.Escape())
		return
	}

	transport.SetHeaders(w.Header(), metaItem.GetHeaders(responseType))
	if cookieConsumed {
		w.Header().Set("Cache-Control", cache.NoStore.String())
	}
	w.Header().Set("Link", itemLinksWithSearch(metaItem, responseType, langTag, doc).String())

	if notModified {
		transport.WriteNoBody(w, http.StatusNotModified)
		return
	}

	transport.Write(r.Context(), w, output, responseType, http.StatusOK)
}

func (h *handler) itemOptions(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	docID, doc, proceed := h.getDocOrRespond(w, r, h.meta.Escape(ItemPathPattern, langTag))
	if !proceed {
		return
	}
	item := h.meta.Must(ItemPathPattern, langTag, itemParams(docID))

	transport.SetHeaders(w.Header(), item.OptionsHeaders())
	w.Header().Set("Link", itemLinksWithSearch(item, mediatype.Type{}, langTag, doc).String())
	transport.WriteNoBody(w, http.StatusNoContent)
}

func (h *handler) bufferItemHTML(langTag language.Tag, docID catalog.DocumentID, doc catalog.Document, errsUI ui.Errors, banner ui.Banner) ([]byte, error) {
	T := i18n.Func(langTag)
	item := h.meta.Must(ItemPathPattern, langTag, itemParams(docID))

	return ui.BufferHTML(h.itemTemplate[langTag], struct {
		Base ui.BaseDataHTML
		itemData
		Status       StatusData
		FileSizeFmt  string
		WordCountFmt string
		ETagStrong   conditional.StrongETag
		ID           catalog.DocumentID
	}{
		Base: ui.BaseDataHTML{
			Title:           string(doc.Name),
			MetaDescription: T(i18n.TextsItemMetaDescription, doc.Name),
			Lang:            langTag,
			Errors:          errsUI,
			Banner:          banner,
			Breadcrumbs:     item.Ancestors(),
			Links:           itemLinksWithSearch(item, mediatype.HTML, langTag, doc),
		},
		itemData:     newItemData(doc),
		Status:       newStatusData(doc.Status, getStatusTranslation(doc.Status, langTag)),
		FileSizeFmt:  i18n.FormatBytesLocale(doc.Filesize, langTag),
		WordCountFmt: getWordcountFmt(doc.WordCount, langTag),
		ETagStrong:   itemETagStrong(doc),
		ID:           docID,
	})
}

func getWordcountFmt(wordcount int64, langTag language.Tag) string {
	if wordcount > 0 {
		return message.NewPrinter(langTag).Sprintf("%d", wordcount)
	} else {
		return ""
	}
}

// Verify at startup that itemData is valid for gob/ETag encoding
var _ = itemETagStrong(catalog.Document{})

func itemETagStrong(doc catalog.Document) conditional.StrongETag {
	etagStrong, err := conditional.StrongETagFromValue(newItemData(doc))
	if err != nil {
		panic(err)
	}
	return etagStrong
}
