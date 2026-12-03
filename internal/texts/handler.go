package texts

import (
	"customcomplete/internal/catalog"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/meta"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	_ "embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"time"

	"golang.org/x/text/language"
)

var (
	//reused pieces
	//go:embed partials/texts.html
	tmplTexts string
)

type flashName string

const (
	flashCreated                  flashName = "created"
	flashUpdated                  flashName = "updated"
	flashDeleted                  flashName = "deleted"
	flashDeletePreconditionFailed flashName = "delete-precondition-failed"
	flashDeleteNoPrecondition     flashName = "delete-no-precondition"
)

type handler struct {
	service            *catalog.Service
	meta               meta.Meta
	collectionTemplate map[language.Tag]*template.Template
	createFormTemplate map[language.Tag]*template.Template
	itemTemplate       map[language.Tag]*template.Template
	statusTemplate     map[language.Tag]*template.Template
	editFormTemplate   map[language.Tag]*template.Template
	deleteFormTemplate map[language.Tag]*template.Template
}

func (h *handler) Register(mux *transport.Mux) {
	collection := h.meta.MustPath(CollectionPath)
	mux.HandleOptions(collection, h.collectionOptions)
	mux.HandleGet(collection, h.collection)
	mux.HandlePost(collection, h.create)

	createForm := h.meta.MustPath(CreateFormPath)
	mux.HandleOptions(createForm, h.createFormOptions)
	mux.HandleGet(createForm, h.createForm)

	item := h.meta.MustPath(ItemPathPattern)
	mux.HandleOptions(item, h.itemOptions)
	mux.HandleGet(item, h.item)
	mux.HandlePost(item, h.update)
	mux.HandlePatch(item, h.patch)
	mux.HandleDelete(item, h.delete)

	editForm := h.meta.MustPath(EditFormPathPattern)
	mux.HandleOptions(editForm, h.editFormOptions)
	mux.HandleGet(editForm, h.editForm)

	deleteForm := h.meta.MustPath(DeleteFormPathPattern)
	mux.HandleOptions(deleteForm, h.deleteFormOptions)
	mux.HandleGet(deleteForm, h.deleteForm)
	mux.HandlePost(deleteForm, h.delete)

	status := h.meta.MustPath(StatusPathPattern)
	mux.HandleOptions(status, h.statusOptions)
	mux.HandleGet(status, h.status)

	file := h.meta.MustPath(FilePathPattern)
	mux.HandleOptions(file, h.fileOptions)
	mux.HandleGet(file, h.file)
	mux.HandlePut(file, h.replaceFile)
}

func NewHandler(service *catalog.Service, baseTemplates *ui.BaseTemplates, meta meta.Meta) (h *handler, err error) {

	h = &handler{
		meta: meta,
	}
	if err := baseTemplates.WithHTML(tmplTexts); err != nil {
		return nil, err
	}
	if err = h.initCollection(baseTemplates); err != nil {
		return nil, err
	}
	if err = h.initCreateForm(baseTemplates); err != nil {
		return nil, err
	}
	if err = h.initItem(baseTemplates); err != nil {
		return nil, err
	}
	if err = h.initStatus(baseTemplates); err != nil {
		return nil, err
	}
	if err = h.initEditForm(baseTemplates); err != nil {
		return nil, err
	}
	if err = h.initDeleteForm(baseTemplates); err != nil {
		return nil, err
	}

	h.service = service

	return h, nil
}

func consumeFlash(w http.ResponseWriter, r *http.Request, path httpath.Path, names ...flashName) (flash string) {
	T := i18n.TranslateFuncFromContext(r.Context())
	for _, cookie := range r.Cookies() {
		if slices.ContainsFunc(names, func(n flashName) bool { return string(n) == cookie.Name }) {
			switch cookie.Name {
			case string(flashCreated):
				flash = T(i18n.TextsCreateFlashSuccess)
			case string(flashUpdated):
				flash = T(i18n.TextsUpdateFlashSuccess)
			case string(flashDeleted):
				name, err := url.QueryUnescape(cookie.Value)
				if err != nil {
					slog.WarnContext(r.Context(), fmt.Sprintf("Cookie Value %s of cookie %s not unescapeable", cookie.Value, cookie.Name))
					name = ""
				}
				flash = T(i18n.TextsDeleteFlashSuccess, name)
			case string(flashDeletePreconditionFailed):
				flash = T(i18n.TextsDeletePrecondition)
			case string(flashDeleteNoPrecondition):
				flash = T(i18n.TextsDeleteNoPrecondition)
			}
			cookie.Path = path.String()
			cookie.MaxAge = -1
			cookie.Expires = time.Unix(0, 0)
			http.SetCookie(w, cookie)
			return
		}
	}
	return
}
