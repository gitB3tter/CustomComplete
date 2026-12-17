package texts

import (
	"customcomplete/internal/cache"
	"customcomplete/internal/i18n"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	_ "embed"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/conditional"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"
)

var (
	//go:embed collection.html
	collectionTemplate string
	CollectionPath     routepath.Path = routes.TextsCollectionPath
)

func (h *handler) initCollection(base *ui.BaseTemplates) (err error) {
	h.collectionTemplate, err = base.BuildHTML(collectionTemplate)
	return
}

func (h *handler) collection(w http.ResponseWriter, r *http.Request) {

	langTag, responseType, _, proceed := transport.NegotiateMeta(w, r, h.meta, CollectionPath)
	if !proceed {
		return
	}
	m := h.meta.Must(CollectionPath, langTag, nil)

	refs, err := h.service.GetDocumentRefs()
	if err != nil {
		transport.InternalError(w, r, err, m.Escape())
		return
	}

	expand := map[routepath.Pattern][]meta.LinkExpand{
		ItemPathPattern: make([]meta.LinkExpand, 0, len(refs)),
	}
	for _, ref := range refs {
		expand[ItemPathPattern] = append(expand[ItemPathPattern], meta.LinkExpand{
			Params: map[routepath.Param]string{
				textID: strconv.FormatInt(int64(ref.ID), 10),
			},
			Title: string(ref.Name),
		})
	}

	links := m.Links(responseType, expand)

	var (
		output         []byte
		cookieConsumed bool
	)
	switch responseType {
	case mediatype.HTML:
		data := struct {
			Base       ui.BaseDataHTML
			Items      weblinking.Links
			CreateForm weblinking.Link
		}{
			Base: ui.BaseDataHTML{
				Title:           m.Title(),
				MetaDescription: m.Description(),
				Lang:            langTag,
				Breadcrumbs:     m.Ancestors(),
				Links:           links.Exclude(weblinking.Item, weblinking.CreateForm),
			},
			Items: links.Filter(weblinking.Item),
		}
		if createForm, ok := links.First(weblinking.CreateForm); ok {
			data.CreateForm = createForm
		}
		if _, cookieConsumed = consumeFlash(w, r, CollectionPath, flashDeleted); cookieConsumed {
			data.Base.Banner = ui.Banner{
				Kind:    ui.BannerSuccess,
				Message: h.meta.MustResource(ItemPathPattern).Delete.Success(langTag),
			}
		}
		output, err = ui.BufferHTML(h.collectionTemplate[langTag], data)
	case mediatype.LinksetJSON:
		output, err = json.Marshal(links)
	case mediatype.Linkset:
		output = []byte(links.Linkset())
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		transport.InternalError(w, r, err, m.Escape())
		return
	}

	w.Header().Set("Link", links.Exclude(weblinking.Item).String())
	transport.SetHeaders(w.Header(), m.GetHeaders(responseType))
	if cookieConsumed {
		w.Header().Set("Cache-Control", cache.NoStore.String())
	} else {
		etagWeak := conditional.WeakETagFromBytes(output)
		w.Header().Set("ETag", etagWeak.String())
		if conditional.IfNoneMatch(r.Header.Values("If-None-Match"), etagWeak) {
			transport.WriteNoBody(w, http.StatusNotModified)
			return
		}
	}

	transport.Write(r.Context(), w, output, responseType, http.StatusOK)
}

func (h *handler) collectionOptions(w http.ResponseWriter, r *http.Request) {
	res := h.meta.Must(CollectionPath, i18n.LangTagFromContext(r.Context()), nil)
	transport.SetHeaders(w.Header(), res.OptionsHeaders())
	w.Header().Set("Link", res.Links(mediatype.Type{}, nil).String())
	transport.WriteNoBody(w, http.StatusNoContent)
}
