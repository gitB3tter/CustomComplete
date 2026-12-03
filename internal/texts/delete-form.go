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
	ETagStrong transport.ETagStrong
}

func (h *handler) initDeleteForm(base *ui.BaseTemplates) (err error) {
	h.deleteFormTemplate, err = base.BuildHTML(deleteFormPartialTemplate, deleteFormTemplate)
	return
}

func (h *handler) deleteForm(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	metaGet := h.meta.MustGet(DeleteFormPathPattern, langTag)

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

func (h *handler) deleteFormOptions(w http.ResponseWriter, r *http.Request) {
	metaOptions := h.meta.MustOptions(DeleteFormPathPattern, i18n.LangTagFromContext(r.Context()))
	docID, _, proceed := h.getDocOrRespond(w, r, metaOptions.Escape())
	if !proceed {
		return
	}
	metaOptions = metaOptions.WithParams(itemParams(docID))

	transport.SetHeaders(w.Header(), metaOptions.Headers())
	w.Header().Set("Link", metaOptions.Links().String())
	transport.WriteNoBody(r.Context(), w, http.StatusNoContent)
}
