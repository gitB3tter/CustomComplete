package texts

import (
	"customcomplete/internal/catalog"
	"customcomplete/internal/errs"
	"customcomplete/internal/i18n"
	"customcomplete/internal/meta"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"errors"
	"net/http"

	"github.com/gitB3tter/httpkit/conditional"

	"github.com/gitB3tter/httpkit/weblinking"

	"golang.org/x/text/language"
)

func (h *handler) delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)
	escapeParent := h.meta.Escape(ItemPathPattern, langTag)

	docID, doc, proceed := h.getDocOrRespond(w, r, escapeParent)
	if !proceed {
		return
	}
	item := h.meta.Must(ItemPathPattern, langTag, itemParams(docID))
	itemEscape := item.Link(weblinking.About).WithTitle(string(doc.Name))

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
				transport.ContentTooLarge(w, r, i18n.FormatBytesLocale(h.meta.MustResource(DeleteFormPathPattern).Post.MaxContentSize, langTag), itemEscape)
			} else {
				transport.BadRequest(w, r, i18n.Translate(langTag, i18n.HTTPErrorBodyNotParseable), itemEscape)
			}
			return
		}
	}

	etagStrong := itemETagStrong(doc)
	if errPrecondition := conditional.IfMatch(ifMatchValues(r), etagStrong); errPrecondition != nil {
		h.respondDeletePrecondition(w, r, item, docID, doc, errPrecondition, itemEscape)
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
		redirectPath := item.DeleteRedirectPath()
		setFlash(w, redirectPath, flashDeleted)
		transport.SeeOther(w, r, redirectPath, item.DeleteSuccess())
		return
	}

	w.Header().Set("Link", item.DeleteLinks().String())
	transport.WriteNoBody(w, http.StatusNoContent)
}

func (h *handler) respondDeletePrecondition(
	w http.ResponseWriter,
	r *http.Request,
	item meta.Instance,
	docID catalog.DocumentID,
	doc catalog.Document,
	errPrecondition error,
	itemEscape weblinking.Link,
) {
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)

	if transport.IsFullDocumentNavigation(r) {
		itemPath := item.Path()
		var flash flashName
		var message string
		if errors.Is(errPrecondition, conditional.ErrPreconditionFailed) {
			flash = flashDeletePreconditionFailed
			message = i18n.Translate(langTag, i18n.TextsDeletePrecondition)
		} else {
			flash = flashDeleteNoPrecondition
			message = i18n.Translate(langTag, i18n.TextsDeleteNoPrecondition)
		}
		setFlash(w, itemPath, flash)
		transport.SeeOther(
			w,
			r,
			itemPath,
			message,
		)
		return
	}

	status := preconditionStatus(errPrecondition)
	T := i18n.Func(langTag)
	var detail, htmlMessage string
	if errors.Is(errPrecondition, conditional.ErrPreconditionFailed) {
		detail = T(i18n.TextsDeletePreconditionFailed)
		htmlMessage = T(i18n.TextsDeletePrecondition)
	} else {
		detail = T(i18n.TextsDeletePreconditionRequired)
		htmlMessage = T(i18n.TextsDeleteNoPrecondition)
	}

	transport.WriteError(
		w, r,
		status,
		transport.ProblemGeneric(detail),
		weblinking.Links{itemEscape},
		func(langTag language.Tag) ([]byte, error) {
			return h.bufferItemHTML(
				langTag, docID, doc,
				ui.Errors{{Message: htmlMessage}},
				ui.Banner{},
			)
		},
	)
}
