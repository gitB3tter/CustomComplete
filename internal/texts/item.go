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
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	_ "embed"
	"encoding/json"
	"net/http"
	"strconv"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

var (
	//go:embed item.html
	templateItem    string
	ItemPathPattern httpath.PathTemplate = CollectionPath.JoinParam(textID)
	ItemSchemaPath  httpath.Path         = schemaPath.Join("item")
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

func itemParams(docID catalog.DocumentID) map[httpath.PathParam]string {
	return map[httpath.PathParam]string{
		textID: strconv.FormatInt(int64(docID), 10),
	}
}

func itemLinksWithSearch(metaGet meta.RequestGet, langTag language.Tag, docID catalog.DocumentID, doc catalog.Document) weblinking.Links {
	links := metaGet.Links(nil)
	if doc.Status == catalog.StatusComplete {
		links = append(
			links,
			weblinking.New(weblinking.Search, routes.RootPath.Join("suggestions").URL()).
				WithQueryVal("textID", strconv.FormatInt(int64(docID), 10)).
				WithTitle(i18n.Translate(langTag, i18n.SuggestionsTitleFilteredTextID, doc.Name)),
		)
	}
	return links
}

func (h *handler) item(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	metaGet := h.meta.MustGet(ItemPathPattern, langTag)

	responseType, proceed := transport.NegotiateOr406(w, r,
		metaGet.Escape(), metaGet.ResponseTypes())
	if !proceed {
		return
	}
	metaGet = metaGet.WithResponseType(responseType)

	docID, doc, proceed := h.getDocOrRespond(w, r, metaGet.Escape())
	if !proceed {
		return
	}
	metaGet = metaGet.WithParams(itemParams(docID))

	var (
		output          []byte
		etag            string
		notModified     bool
		errPrecondition *transport.ErrorPrecondition
		err             error
	)
	switch responseType {
	case mediatypes.HTML:
		selfPath := metaGet.Path()
		if noPre := consumeFlash(w, r, selfPath, flashDeleteNoPrecondition); noPre != "" {
			errPrecondition = new(transport.ErrPrecondition(http.StatusPreconditionRequired, langTag))
		} else if preFailed := consumeFlash(w, r, selfPath, flashDeletePreconditionFailed); preFailed != "" {
			errPrecondition = new(transport.ErrPrecondition(http.StatusPreconditionFailed, langTag))
		}
		flash := consumeFlash(w, r, selfPath, flashCreated, flashUpdated)
		output, err = h.bufferItemHTML(langTag, docID, doc, flash, errPrecondition)
		if err == nil {
			etagWeak := transport.GetEtagWeak(output)
			etag = string(etagWeak)
			notModified = errPrecondition == nil && transport.ETagMatchWeak(r.Header.Values("If-None-Match"), etagWeak)
		}
	case mediatypes.JSON:
		etagStrong := itemETagStrong(doc)
		etag = string(etagStrong)
		if transport.ETagMatchWeak(r.Header.Values("If-None-Match"), etagStrong) {
			notModified = true
		} else {
			output, err = json.Marshal(newItemData(doc))
		}
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		transport.InternalError(w, r, err, metaGet.Escape())
		return
	}

	transport.SetHeaders(w.Header(), metaGet.Headers())
	w.Header().Set("ETag", etag)
	w.Header().Set("Link", itemLinksWithSearch(metaGet, langTag, docID, doc).String())

	if errPrecondition != nil {
		transport.SetErrorHeaders(w.Header())
		transport.Write(r.Context(), w, output, responseType, http.StatusConflict)
		return
	}

	if notModified {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	transport.Write(r.Context(), w, output, responseType, http.StatusOK)
}

func (h *handler) itemOptions(w http.ResponseWriter, r *http.Request) {
	metaOptions := h.meta.MustOptions(ItemPathPattern, i18n.LangTagFromContext(r.Context()))
	docID, _, proceed := h.getDocOrRespond(w, r, metaOptions.Escape())
	if !proceed {
		return
	}
	metaOptions = metaOptions.WithParams(itemParams(docID))

	transport.SetHeaders(w.Header(), metaOptions.Headers())
	w.Header().Set("Link", metaOptions.Links().String())
	transport.WriteNoBody(r.Context(), w, http.StatusNoContent)
}

func (h *handler) bufferItemHTML(langTag language.Tag, docID catalog.DocumentID, doc catalog.Document, flash string, errPrecondition *transport.ErrorPrecondition) ([]byte, error) {
	T := i18n.Func(langTag)
	metaGet := h.meta.MustGet(ItemPathPattern, langTag).
		WithParams(itemParams(docID)).
		WithResponseType(mediatypes.HTML)

	return ui.BufferHTML(h.itemTemplate[langTag], struct {
		Base ui.BaseDataHTML
		itemData
		Status            StatusData
		ErrorPrecondition *transport.ErrorPrecondition
		FileSizeFmt       string
		WordCountFmt      string
		ETagStrong        transport.ETagStrong
		Flash             string
		ID                catalog.DocumentID
	}{
		Base: ui.BaseDataHTML{
			Title:           string(doc.Name),
			MetaDescription: T(i18n.TextsItemMetaDescription, doc.Name),
			Lang:            langTag,
			HasError:        errPrecondition != nil,
			Breadcrumbs:     metaGet.Ancestors(),
			Links:           itemLinksWithSearch(metaGet, langTag, docID, doc),
		},
		itemData:          newItemData(doc),
		Status:            newStatusData(doc.Status, getStatusTranslation(doc.Status, langTag)),
		ErrorPrecondition: errPrecondition,
		FileSizeFmt:       i18n.FormatBytesLocale(doc.Filesize, langTag),
		WordCountFmt:      getWordcountFmt(doc.WordCount, langTag),
		ETagStrong:        itemETagStrong(doc),
		Flash:             flash,
		ID:                docID,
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

func itemETagStrong(doc catalog.Document) transport.ETagStrong {
	etagStrong, err := transport.GetEtagStrong(newItemData(doc))
	if err != nil {
		panic(err)
	}
	return etagStrong
}
