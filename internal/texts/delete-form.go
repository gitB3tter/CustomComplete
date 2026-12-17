package texts

import (
	"customcomplete/internal/catalog"
	"customcomplete/internal/constraints"
	"customcomplete/internal/i18n"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	_ "embed"
	"net/http"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/conditional"

	"github.com/gitB3tter/httpkit/mediatype"
)

var (
	//go:embed partials/delete-form.html
	deleteFormPartialTemplate string
	//go:embed delete-form.html
	deleteFormTemplate    string
	DeleteFormPathPattern routepath.Template = ItemPathPattern.MustJoin("delete")
)

type deleteFormData struct {
	ID         catalog.DocumentID
	Name       constraints.Label
	ETagStrong conditional.StrongETag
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
	case mediatype.HTML:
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
	etagWeak := conditional.WeakETagFromBytes(output)
	w.Header().Set("ETag", etagWeak.String())
	if conditional.IfNoneMatch(r.Header.Values("If-None-Match"), etagWeak) {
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
	w.Header().Set("Link", metaDeleteForm.Links(mediatype.Type{}, itemExpand(doc)).String())
	transport.WriteNoBody(w, http.StatusNoContent)
}
