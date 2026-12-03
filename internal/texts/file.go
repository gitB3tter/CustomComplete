package texts

import (
	"customcomplete/internal/catalog"
	"customcomplete/internal/errs"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/transport"
	"net/http"
)

var (
	FilePathPattern httpath.PathTemplate = ItemPathPattern.Join("file")
	FileSchemaPath  httpath.Path         = ItemSchemaPath.Join("file")
)

func (h *handler) file(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	metaGet := h.meta.MustGet(FilePathPattern, langTag)
	escapeParent := metaGet.Escape()

	responseType, proceed := transport.NegotiateOr406(w, r, escapeParent, metaGet.ResponseTypes())
	if !proceed {
		return
	}
	metaGet = metaGet.WithResponseType(responseType)

	docID, doc, proceed := h.getDocOrRespond(w, r, escapeParent)
	if !proceed {
		return
	}
	metaGet = metaGet.WithParams(itemParams(docID))
	itemEscape := metaGet.Escape().WithTitle(string(doc.Name))

	etagStrong := transport.GetEtagStrongLiteral(string(doc.Hash))
	notModified := transport.ETagMatchWeak(r.Header.Values("If-None-Match"), etagStrong)

	var contents catalog.SourceContents
	var err error
	if !notModified {
		switch responseType {
		case mediatypes.TextPlain:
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

	transport.SetHeaders(w.Header(), metaGet.Headers())
	w.Header().Set("ETag", string(etagStrong))
	w.Header().Set("Link", metaGet.Links(map[httpath.Pattern][]meta.LinkExpand{
		ItemPathPattern: {{Title: string(doc.Name)}},
	}).String())
	if notModified {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	if r.URL.Query().Has("download") {
		w.Header().Set("Content-Disposition", `attachment; filename="`+string(doc.Filename)+`.txt"`)
	} else {
		w.Header().Set("Content-Disposition", `inline; filename="`+string(doc.Filename)+`.txt"`)
	}

	transport.Write(r.Context(), w, contents, responseType, http.StatusOK)
}

func (h *handler) fileOptions(w http.ResponseWriter, r *http.Request) {
	metaOptions := h.meta.MustOptions(FilePathPattern, i18n.LangTagFromContext(r.Context()))
	docID, _, proceed := h.getDocOrRespond(w, r, metaOptions.Escape())
	if !proceed {
		return
	}
	metaOptions = metaOptions.WithParams(itemParams(docID))

	transport.SetHeaders(w.Header(), metaOptions.Headers())
	w.Header().Set("Link", metaOptions.Links().String())
	transport.WriteNoBody(r.Context(), w, http.StatusNoContent)
}
