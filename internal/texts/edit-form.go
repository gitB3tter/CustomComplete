package texts

import (
	"customcomplete/internal/catalog"
	"customcomplete/internal/constraints"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	_ "embed"
	"errors"
	"net/http"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

var (
	//go:embed edit-form.html
	tmplEditForm        string
	EditFormPathPattern httpath.PathTemplate = ItemPathPattern.Join("edit")
)

type EditFormData struct {
	formData
	ErrorPrecondition *transport.ErrorPrecondition
	FileName          constraints.SafeFilename
	FileSizeFmt       string
	WordCount         int64
	WordCountFmt      string
	ETagStrong        transport.ETagStrong
}

func newEditFormData(userData FormUserData, doc catalog.Document, err error, etagStrong transport.ETagStrong, langTag language.Tag) (formdata EditFormData) {
	formdata = EditFormData{
		formData:     newFormData(userData, err, langTag),
		FileName:     doc.Filename,
		FileSizeFmt:  message.NewPrinter(langTag).Sprintf("%d", doc.Filesize),
		WordCount:    doc.WordCount,
		WordCountFmt: message.NewPrinter(langTag).Sprintf("%d", doc.WordCount),
		ETagStrong:   etagStrong,
	}
	if err, ok := errors.AsType[*transport.ErrorPrecondition](err); ok {
		formdata.ErrorPrecondition = err
	}
	return formdata
}

func (ed EditFormData) HasErrors() bool {
	return ed.ErrorPrecondition != nil || len(ed.Errors) > 0
}

func (h *handler) initEditForm(base *ui.BaseTemplates) (err error) {
	h.editFormTemplate, err = base.BuildHTML(tmplEditForm)
	return
}

func (h *handler) editForm(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	metaGet := h.meta.MustGet(EditFormPathPattern, langTag)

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
	itemEscape := metaGet.Escape().WithTitle(string(doc.Name))

	var output []byte
	var err error
	switch responseType {
	case mediatypes.HTML:
		output, err = h.bufferEditForm(langTag, docID, doc.Name, newEditFormData(
			FormUserData{
				Name:   string(doc.Name),
				Source: keep,
			}, doc, nil, itemETagStrong(doc), langTag))
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		transport.InternalError(w, r, err, itemEscape)
		return
	}

	transport.SetHeaders(w.Header(), metaGet.Headers())
	w.Header().Set("Link", metaGet.Links(map[httpath.Pattern][]meta.LinkExpand{
		ItemPathPattern: {{Title: string(doc.Name)}},
	}).String())
	etagWeak := transport.GetEtagWeak(output)
	w.Header().Set("ETag", string(etagWeak))
	if transport.ETagMatchWeak(r.Header.Values("If-None-Match"), etagWeak) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	transport.Write(r.Context(), w, output, responseType, http.StatusOK)
}

func (h *handler) editFormOptions(w http.ResponseWriter, r *http.Request) {
	metaOptions := h.meta.MustOptions(EditFormPathPattern, i18n.LangTagFromContext(r.Context()))
	docID, _, proceed := h.getDocOrRespond(w, r, metaOptions.Escape())
	if !proceed {
		return
	}
	metaOptions = metaOptions.WithParams(itemParams(docID))

	transport.SetHeaders(w.Header(), metaOptions.Headers())
	w.Header().Set("Link", metaOptions.Links().String())
	transport.WriteNoBody(r.Context(), w, http.StatusNoContent)
}

func (h *handler) bufferEditForm(langTag language.Tag, docID catalog.DocumentID, docName constraints.Label, data EditFormData) ([]byte, error) {
	T := i18n.Func(langTag)
	metaGet := h.meta.MustGet(EditFormPathPattern, langTag).WithParams(itemParams(docID))

	return ui.BufferHTML(h.editFormTemplate[langTag], struct {
		Base ui.BaseDataHTML
		ID   catalog.DocumentID
		EditFormData
	}{
		Base: ui.BaseDataHTML{
			Title:           T(i18n.TextsEditFormTitle, docName),
			MetaDescription: T(i18n.TextsEditFormMetaDescription, docName),
			Lang:            langTag,
			NoIndex:         true,
			HasError:        data.HasErrors(),
			Back:            metaGet.Escape().WithTitle(string(docName)),
		},
		ID:           docID,
		EditFormData: data,
	})
}
