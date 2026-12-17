package texts

import (
	"customcomplete/internal/i18n"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	_ "embed"
	"net/http"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/conditional"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

var (
	//go:embed create-form.html
	createFormTemplate string
	CreateFormPath     routepath.Path = CollectionPath.MustJoin("new")
)

func (h *handler) initCreateForm(base *ui.BaseTemplates) (err error) {
	h.createFormTemplate, err = base.BuildHTML(createFormTemplate)
	return
}

func (h *handler) createForm(w http.ResponseWriter, r *http.Request) {

	langTag, responseType, _, proceed := transport.NegotiateMeta(w, r, h.meta, CreateFormPath)
	if !proceed {
		return
	}
	m := h.meta.Must(CreateFormPath, langTag, nil)

	userData := FormUserData{}
	if text := m.QueryString(r.URL.Query(), "text"); text != "" {
		userData.Source = textField
		userData.Text = text
	}

	var output []byte
	var err error
	switch responseType {
	case mediatype.HTML:
		output, err = h.bufferCreateForm(langTag, newFormData(userData, langTag), nil, ui.Banner{})
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		transport.InternalError(w, r, err, m.Escape())
		return
	}

	transport.SetHeaders(w.Header(), m.GetHeaders(responseType))
	etagWeak := conditional.WeakETagFromBytes(output)
	w.Header().Set("ETag", etagWeak.String())
	w.Header().Set("Link", m.Links(responseType, nil).String())
	if conditional.IfNoneMatch(r.Header.Values("If-None-Match"), etagWeak) {
		transport.WriteNoBody(w, http.StatusNotModified)
		return
	}

	transport.Write(r.Context(), w, output, responseType, http.StatusOK)
}

func (h *handler) bufferCreateForm(langTag language.Tag, formdata formData, errsUI ui.Errors, banner ui.Banner) ([]byte, error) {

	metaCreateForm := h.meta.Must(CreateFormPath, langTag, nil)
	metaCollection := h.meta.Must(CollectionPath, langTag, nil)

	return ui.BufferHTML(h.createFormTemplate[langTag], struct {
		Base ui.BaseDataHTML
		formData
		ClientSuccess ui.Banner
		ClientError   ui.Banner
	}{
		Base: ui.BaseDataHTML{
			Title:           metaCreateForm.Title(),
			MetaDescription: metaCreateForm.Description(),
			Lang:            langTag,
			NoIndex:         true,
			Banner:          banner,
			Errors:          errsUI,
			ErrorSummary:    true,
			Back:            metaCreateForm.Escape(),
			Links:           metaCreateForm.Links(mediatype.HTML, nil),
		},
		formData: formdata,
		ClientSuccess: ui.Banner{
			Kind:    ui.BannerSuccess,
			Message: metaCollection.ModifiedSuccess()},
		ClientError: ui.Banner{
			Kind:    ui.BannerError,
			Message: i18n.Translate(langTag, i18n.TextsCreateFormError),
			Link: metaCollection.Link(weblinking.Collection).
				WithTitle(i18n.Translate(langTag, i18n.TextsCreateFormErrorLabelLink))},
	})
}

func (h *handler) createFormOptions(w http.ResponseWriter, r *http.Request) {
	res := h.meta.Must(CreateFormPath, i18n.LangTagFromContext(r.Context()), nil)
	transport.SetHeaders(w.Header(), res.OptionsHeaders())
	w.Header().Set("Link", res.Links(mediatype.Type{}, nil).String())
	transport.WriteNoBody(w, http.StatusNoContent)
}
