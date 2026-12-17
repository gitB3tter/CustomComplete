package texts

import (
	"customcomplete/internal/catalog"
	"customcomplete/internal/errs"
	"customcomplete/internal/i18n"
	"customcomplete/internal/transport"
	"net/http"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/conditional"

	"github.com/gitB3tter/httpkit/mediatype"
)

var (
	FilePathPattern routepath.Template = ItemPathPattern.MustJoin("file")
	FileSchemaPath  routepath.Path     = ItemSchemaPath.MustJoin("file")
)

func (h *handler) file(w http.ResponseWriter, r *http.Request) {
	langTag, responseType, escapeParent, proceed := transport.NegotiateMeta(w, r, h.meta, FilePathPattern)
	if !proceed {
		return
	}

	docID, doc, proceed := h.getDocOrRespond(w, r, escapeParent)
	if !proceed {
		return
	}
	res := h.meta.Must(FilePathPattern, langTag, itemParams(docID))
	itemEscape := res.Escape().WithTitle(string(doc.Name))

	etagStrong := conditional.StrongETagLiteral(string(doc.Hash))
	notModified := conditional.IfNoneMatch(r.Header.Values("If-None-Match"), etagStrong)

	var contents catalog.SourceContents
	var err error
	if !notModified {
		switch responseType {
		case mediatype.TextPlain:
			contents, err = h.service.GetSourceContents(docID)
		default:
			panic(transport.ErrUnhandledMediaType(responseType))
		}
		if err != nil {
			if errs.HasCode(err, errs.CodeNotFound) {
				transport.NotFound(w, r, escapeParent)
			} else {
				transport.InternalError(w, r, err, itemEscape)
			}
			return
		}
	}

	transport.SetHeaders(w.Header(), res.GetHeaders(responseType))
	w.Header().Set("ETag", etagStrong.String())
	w.Header().Set("Link", res.Links(responseType, itemExpand(doc)).String())
	if notModified {
		transport.WriteNoBody(w, http.StatusNotModified)
		return
	}

	if res.HasQueryParam(r.URL.Query(), "download") {
		w.Header().Set("Content-Disposition", `attachment; filename="`+string(doc.Filename)+`.txt"`)
	} else {
		w.Header().Set("Content-Disposition", `inline; filename="`+string(doc.Filename)+`.txt"`)
	}

	transport.Write(r.Context(), w, contents, responseType, http.StatusOK)
}

func (h *handler) fileOptions(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	docID, doc, proceed := h.getDocOrRespond(w, r, h.meta.Escape(FilePathPattern, langTag))
	if !proceed {
		return
	}
	res := h.meta.Must(FilePathPattern, langTag, itemParams(docID))

	transport.SetHeaders(w.Header(), res.OptionsHeaders())
	w.Header().Set("Link", res.Links(mediatype.Type{}, itemExpand(doc)).String())
	transport.WriteNoBody(w, http.StatusNoContent)
}
