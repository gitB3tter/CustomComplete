package texts

import (
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	_ "embed"
	"encoding/json"
	"net/http"
	"strconv"
)

var (
	//go:embed collection.html
	collectionTemplate string
	CollectionPath     httpath.Path = routes.RootPath.Join("texts")
)

func (h *handler) initCollection(base *ui.BaseTemplates) (err error) {
	h.collectionTemplate, err = base.BuildHTML(collectionTemplate)
	return
}

func (h *handler) collection(w http.ResponseWriter, r *http.Request) {

	langTag := i18n.LangTagFromContext(r.Context())
	metaGet := h.meta.MustGet(CollectionPath, langTag)

	responseType, proceed := transport.NegotiateOr406(w, r,
		metaGet.Escape(), metaGet.ResponseTypes())
	if !proceed {
		return
	}
	metaGet = metaGet.WithResponseType(responseType)

	refs, err := h.service.GetDocumentRefs()
	if err != nil {
		transport.InternalError(w, r, err, metaGet.Escape())
		return
	}

	expand := map[httpath.Pattern][]meta.LinkExpand{
		ItemPathPattern: make([]meta.LinkExpand, 0, len(refs)),
	}
	for _, ref := range refs {
		expand[ItemPathPattern] = append(expand[ItemPathPattern], meta.LinkExpand{
			Params: map[httpath.PathParam]string{
				textID: strconv.FormatInt(int64(ref.ID), 10),
			},
			Title: string(ref.Name),
		})
	}

	links := metaGet.Links(expand)

	var output []byte
	switch responseType {
	case mediatypes.HTML:
		data := struct {
			Base       ui.BaseDataHTML
			Items      weblinking.Links
			Flash      string
			CreateForm weblinking.Link
		}{
			Base: ui.BaseDataHTML{
				Title:           metaGet.Title(),
				MetaDescription: metaGet.Description(),
				Lang:            langTag,
				Breadcrumbs:     metaGet.Ancestors(),
			},
			Items: links.Filter(weblinking.Item),
			Flash: consumeFlash(w, r, CollectionPath, flashDeleted),
		}
		if createForm, ok := links.First(weblinking.CreateForm); ok {
			data.CreateForm = createForm
		}
		output, err = ui.BufferHTML(h.collectionTemplate[langTag], data)
	case mediatypes.LinksetJSON:
		output, err = json.Marshal(links)
	case mediatypes.Linkset:
		output = []byte(links.Linkset())
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		transport.InternalError(w, r, err, metaGet.Escape())
		return
	}

	transport.SetHeaders(w.Header(), metaGet.Headers())
	etagWeak := transport.GetEtagWeak(output)
	w.Header().Set("ETag", string(etagWeak))
	w.Header().Set("Link", links.Exclude(weblinking.Item).String())
	if transport.ETagMatchWeak(r.Header.Values("If-None-Match"), etagWeak) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	transport.Write(r.Context(), w, output, responseType, http.StatusOK)
}

func (h *handler) collectionOptions(w http.ResponseWriter, r *http.Request) {
	metaOptions := h.meta.MustOptions(CollectionPath, i18n.LangTagFromContext(r.Context()))
	transport.SetHeaders(w.Header(), metaOptions.Headers())
	w.Header().Set("Link", metaOptions.Links().String())
	transport.WriteNoBody(r.Context(), w, http.StatusNoContent)
}
