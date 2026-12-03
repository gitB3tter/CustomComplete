package texts

import (
	"customcomplete/internal/catalog"
	"customcomplete/internal/errs"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/transport"
	"customcomplete/internal/weblinking"
	"net/http"
	"net/url"
)

func (h *handler) delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)
	metaDelete := h.meta.MustDelete(ItemPathPattern, langTag)
	escapeParent := metaDelete.Escape()

	docID, doc, proceed := h.getDocOrRespond(w, r, escapeParent)
	if !proceed {
		return
	}
	metaDelete = metaDelete.WithParams(itemParams(docID))
	itemEscape := metaDelete.Escape().WithTitle(string(doc.Name))

	etagStrong := itemETagStrong(doc)
	if errPrecondition := transport.PreconditionHeaderOrForm(etagStrong, r, langTag); errPrecondition != nil {
		h.respondDeleteErrors(w, r, metaDelete, docID, doc, *errPrecondition, etagStrong, itemEscape)
		return
	}

	if err := h.service.DeleteDocument(docID); err != nil {
		if errs.HasCode(err, errs.CodeNotFound) {
			transport.NotFound(w, r, escapeParent)
			return
		}
		transport.InternalError(w, r, err, itemEscape)
		return
	}

	if transport.IsFullDocumentNavigation(r) {
		redirectPath := metaDelete.RedirectPath()
		http.SetCookie(w, &http.Cookie{
			Name:   string(flashDeleted),
			Value:  url.QueryEscape(string(doc.Name)),
			MaxAge: 60,
			Path:   redirectPath.String(),
		})
		transport.SeeOther(w, r, redirectPath, i18n.Func(langTag)(i18n.TextsDeleteFlashSuccess, doc.Name))
		return
	}

	w.Header().Set("Link", metaDelete.Links().String())
	transport.WriteNoBody(ctx, w, http.StatusNoContent)
}

func (h *handler) respondDeleteErrors(
	w http.ResponseWriter,
	r *http.Request,
	metaDelete meta.RequestDelete,
	docID catalog.DocumentID,
	doc catalog.Document,
	errPrecondition transport.ErrorPrecondition,
	etagStrong transport.ETagStrong,
	itemEscape weblinking.Link,
) {
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)

	if transport.IsFullDocumentNavigation(r) {
		itemPath := metaDelete.Path()
		http.SetCookie(w, &http.Cookie{
			Name:   errPrecondition.CustomMessage(string(flashDeletePreconditionFailed), string(flashDeleteNoPrecondition)),
			MaxAge: 60,
			Path:   itemPath.String(),
		})
		transport.SeeOther(
			w,
			r,
			itemPath,
			errPrecondition.CustomMessage(
				i18n.Translate(langTag, i18n.TextsDeletePrecondition),
				i18n.Translate(langTag, i18n.TextsDeleteNoPrecondition),
			),
		)
		return
	}

	responseType := transport.ResolveErrorContentType(r)

	var (
		output []byte
		etag   string
		link   string
		err    error
	)
	switch responseType {
	case mediatypes.HTML:
		output, err = h.bufferItemHTML(langTag, docID, doc, "", &errPrecondition)
		if err == nil {
			etag = string(transport.GetEtagWeak(output))
			link = itemLinksWithSearch(metaDelete.ResourceGet().WithResponseType(mediatypes.HTML), langTag, docID, doc).String()
		}
	case mediatypes.JSON, mediatypes.ProblemJSON:
		output, err = transport.ProblemGeneric(errPrecondition.Error())
		etag = string(etagStrong)
		link = itemEscape.String()
	case mediatypes.TextPlain:
		output = []byte(errPrecondition.Error())
		etag = string(etagStrong)
		link = itemEscape.String()
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		transport.InternalError(w, r, err, itemEscape)
		return
	}

	transport.SetErrorHeaders(w.Header())
	w.Header().Set("ETag", etag)
	w.Header().Set("Link", link)
	transport.Write(ctx, w, output, responseType, errPrecondition.Status())
}
