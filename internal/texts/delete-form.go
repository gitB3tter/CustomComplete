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
	_ "embed"
	"net/http"
)

var (
	//go:embed partials/delete-form.html
	deleteFormPartialTemplate string
	//go:embed delete-form.html
	deleteFormTemplate    string
	DeleteFormPathPattern httpath.PathTemplate = ItemPathPattern.Join("delete")
)

type deleteFormData struct {
	ID         catalog.DocumentID
	Name       constraints.Label
	ETagStrong conditional.ETagStrong
}

func (h *handler) initDeleteForm(base *ui.BaseTemplates) (err error) {
	h.deleteFormTemplate, err = base.BuildHTML(deleteFormPartialTemplate, deleteFormTemplate)
	return
}

func (h *handler) deleteForm(w http.ResponseWriter, r *http.Request) {
	langTag, responseType, escapeParent, proceed := transport.NegotiateMeta(w, r, h.meta, DeleteFormPathPattern)
	if !proceed {
		return
	}

	docID, doc, proceed := h.getDocOrRespond(w, r, escapeParent)
	if !proceed {
		return
	}
	metaDeleteForm := h.meta.Must(DeleteFormPathPattern, langTag, itemParams(docID))
	itemEscape := metaDeleteForm.Escape().WithTitle(string(doc.Name))
	links := metaDeleteForm.Links(responseType, itemExpand(doc))

	var output []byte
	var err error
	switch responseType {
	case mediatypes.HTML:
		T := i18n.Func(langTag)
		output, err = ui.BufferHTML(h.deleteFormTemplate[langTag],
			struct {
				Base ui.BaseDataHTML
				deleteFormData
			}{
				Base: ui.BaseDataHTML{
					Title:           T(i18n.TextsDeleteFormTitle, doc.Name),
					MetaDescription: T(i18n.TextsDeleteFormMetaDescription, doc.Name),
					Lang:            langTag,
					NoIndex:         true,
					Back:            itemEscape,
					Links:           links,
				},
				deleteFormData: deleteFormData{
					ID:         docID,
					Name:       doc.Name,
					ETagStrong: itemETagStrong(doc),
				},
			})
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		transport.InternalError(w, r, err, itemEscape)
		return
	}

	transport.SetHeaders(w.Header(), metaDeleteForm.GetHeaders(responseType))
	w.Header().Set("Link", links.String())
	etagWeak := conditional.GetEtagWeak(output)
	w.Header().Set("ETag", conditional.ETag(etagWeak))
	if conditional.ETagMatchWeak(r.Header.Values("If-None-Match"), etagWeak) {
		transport.WriteNoBody(w, http.StatusNotModified)
		return
	}

	transport.Write(r.Context(), w, output, responseType, http.StatusOK)
}

func (h *handler) deleteFormOptions(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	docID, doc, proceed := h.getDocOrRespond(w, r, h.meta.Escape(DeleteFormPathPattern, langTag))
	if !proceed {
		return
	}
	metaDeleteForm := h.meta.Must(DeleteFormPathPattern, langTag, itemParams(docID))

	transport.SetHeaders(w.Header(), metaDeleteForm.OptionsHeaders())
	w.Header().Set("Link", metaDeleteForm.Links(mediatypes.Type{}, itemExpand(doc)).String())
	transport.WriteNoBody(w, http.StatusNoContent)
}
