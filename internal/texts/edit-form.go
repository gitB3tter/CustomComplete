package texts

import (
	"customcomplete/internal/catalog"
	"customcomplete/internal/conditional"
	"customcomplete/internal/constraints"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	_ "embed"
	"net/http"

	"golang.org/x/text/language"
)

var (
	//go:embed edit-form.html
	tmplEditForm        string
	EditFormPathPattern httpath.PathTemplate = ItemPathPattern.Join("edit")
)

type EditFormData struct {
	formData
	FileName          constraints.SafeFilename
	FileSizeFmt       string
	WordCount         int64
	WordCountFmt      string
	ETagStrong        conditional.ETagStrong
	PreconditionError bool
}

func newEditFormData(userData FormUserData, doc catalog.Document, etagStrong conditional.ETagStrong, langTag language.Tag, preconditionError bool) EditFormData {
	return EditFormData{
		formData:          newFormData(userData, langTag),
		FileName:          doc.Filename,
		FileSizeFmt:       i18n.FormatBytesLocale(doc.Filesize, langTag),
		WordCount:         doc.WordCount,
		WordCountFmt:      getWordcountFmt(doc.WordCount, langTag),
		ETagStrong:        etagStrong,
		PreconditionError: preconditionError,
	}
}

func editFormPreconditionError(langTag language.Tag, itemLink weblinking.Link) ui.ErrorItem {
	T := i18n.Func(langTag)
	return ui.ErrorItem{
		Message: T(i18n.TextsEditFormPrecondition),
		Link:    itemLink.WithTitle(T(i18n.TextsEditFormPreconditionAnchor)),
		NewTab:  true,
	}
}

func (h *handler) initEditForm(base *ui.BaseTemplates) (err error) {
	h.editFormTemplate, err = base.BuildHTML(tmplEditForm)
	return
}

func (h *handler) editForm(w http.ResponseWriter, r *http.Request) {
	langTag, responseType, escapeParent, proceed := transport.NegotiateMeta(w, r, h.meta, EditFormPathPattern)
	if !proceed {
		return
	}

	docID, doc, proceed := h.getDocOrRespond(w, r, escapeParent)
	if !proceed {
		return
	}
	metaEditForm := h.meta.Must(EditFormPathPattern, langTag, itemParams(docID))
	itemEscape := metaEditForm.Escape().WithTitle(string(doc.Name))
	links := metaEditForm.Links(responseType, itemExpand(doc))

	var output []byte
	var err error
	switch responseType {
	case mediatypes.HTML:
		output, err = h.bufferEditForm(
			langTag,
			docID,
			doc,
			FormUserData{
				Name:   string(doc.Name),
				Source: keep,
			},
			nil,
			ui.Banner{},
			false,
		)
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		transport.InternalError(w, r, err, itemEscape)
		return
	}

	transport.SetHeaders(w.Header(), metaEditForm.GetHeaders(responseType))
	w.Header().Set("Link", links.String())
	etagWeak := conditional.GetEtagWeak(output)
	w.Header().Set("ETag", conditional.ETag(etagWeak))
	if conditional.ETagMatchWeak(r.Header.Values("If-None-Match"), etagWeak) {
		transport.WriteNoBody(w, http.StatusNotModified)
		return
	}

	transport.Write(r.Context(), w, output, responseType, http.StatusOK)
}

func (h *handler) editFormOptions(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	docID, doc, proceed := h.getDocOrRespond(w, r, h.meta.Escape(EditFormPathPattern, langTag))
	if !proceed {
		return
	}
	metaEditForm := h.meta.Must(EditFormPathPattern, langTag, itemParams(docID))

	transport.SetHeaders(w.Header(), metaEditForm.OptionsHeaders())
	w.Header().Set("Link", metaEditForm.Links(mediatypes.Type{}, itemExpand(doc)).String())
	transport.WriteNoBody(w, http.StatusNoContent)
}

func (h *handler) bufferEditForm(langTag language.Tag, docID catalog.DocumentID, doc catalog.Document, userData FormUserData, errsUI ui.Errors, banner ui.Banner, preconditionError bool) ([]byte, error) {
	T := i18n.Func(langTag)
	metaEditForm := h.meta.Must(EditFormPathPattern, langTag, itemParams(docID))
	metaItem := h.meta.Must(ItemPathPattern, langTag, itemParams(docID))
	itemEscape := metaEditForm.Escape().WithTitle(string(doc.Name))

	return ui.BufferHTML(h.editFormTemplate[langTag], struct {
		Base ui.BaseDataHTML
		ID   catalog.DocumentID
		EditFormData
		ClientSuccess      ui.Banner
		ClientError        ui.Banner
		ClientPrecondition ui.ErrorItem
	}{
		Base: ui.BaseDataHTML{
			Title:           T(i18n.TextsEditFormTitle, doc.Name),
			MetaDescription: T(i18n.TextsEditFormMetaDescription, doc.Name),
			Lang:            langTag,
			NoIndex:         true,
			Banner:          banner,
			Errors:          errsUI,
			ErrorSummary:    true,
			Back:            itemEscape,
			Links:           metaEditForm.Links(mediatypes.HTML, itemExpand(doc)),
		},
		ID:           docID,
		EditFormData: newEditFormData(userData, doc, itemETagStrong(doc), langTag, preconditionError),
		ClientSuccess: ui.Banner{
			Kind:    ui.BannerSuccess,
			Message: metaItem.ModifiedSuccess(),
		},
		ClientError: ui.Banner{
			Kind:    ui.BannerError,
			Message: T(i18n.TextsEditFormError),
			Link:    itemEscape.WithTitle(T(i18n.TextsEditFormErrorLabelLink)),
		},
		ClientPrecondition: editFormPreconditionError(langTag, itemEscape),
	})
}
