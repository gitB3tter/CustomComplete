package texts

import (
	"customcomplete/internal/catalog"
	"customcomplete/internal/meta"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	_ "embed"
	"html/template"
	"net/http"
	"time"

	"github.com/gitB3tter/httpkit/routepath"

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
	collection := h.meta.MustResource(CollectionPath)
	mux.HandleOptions(collection, h.collectionOptions)
	mux.HandleGet(collection, h.collection)
	mux.HandlePost(collection, h.create)

	createForm := h.meta.MustResource(CreateFormPath)
	mux.HandleOptions(createForm, h.createFormOptions)
	mux.HandleGet(createForm, h.createForm)

	item := h.meta.MustResource(ItemPathPattern)
	mux.HandleOptions(item, h.itemOptions)
	mux.HandleGet(item, h.item)
	mux.HandlePost(item, h.update)
	mux.HandlePatch(item, h.patch)
	mux.HandleDelete(item, h.delete)

	editForm := h.meta.MustResource(EditFormPathPattern)
	mux.HandleOptions(editForm, h.editFormOptions)
	mux.HandleGet(editForm, h.editForm)

	deleteForm := h.meta.MustResource(DeleteFormPathPattern)
	mux.HandleOptions(deleteForm, h.deleteFormOptions)
	mux.HandleGet(deleteForm, h.deleteForm)
	mux.HandlePost(deleteForm, h.delete)

	status := h.meta.MustResource(StatusPathPattern)
	mux.HandleOptions(status, h.statusOptions)
	mux.HandleGet(status, h.status)

	file := h.meta.MustResource(FilePathPattern)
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

func setFlash(w http.ResponseWriter, path routepath.Path, name flashName) {
	http.SetCookie(w, &http.Cookie{
		Name:     string(name),
		Path:     path.String(),
		MaxAge:   60,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// consumeFlash clears every cookie matching names on path and returns the first
// match according to the caller's priority order in names.
func consumeFlash(w http.ResponseWriter, r *http.Request, path routepath.Path, names ...flashName) (flashName, bool) {

	var matched flashName
	if r.Method == http.MethodGet {
		for _, name := range names {
			if _, err := r.Cookie(string(name)); err != nil {
				continue
			}
			http.SetCookie(w, &http.Cookie{
				Name:     string(name),
				Path:     path.String(),
				MaxAge:   -1,
				Expires:  time.Unix(0, 0),
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			})
			if matched == "" {
				matched = name
			}
		}
	}
	return matched, matched != ""
}
