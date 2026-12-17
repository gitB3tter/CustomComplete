package texts

import (
	"customcomplete/internal/conditional"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	_ "embed"
	"net/http"

	"golang.org/x/text/language"
)

var (
	//go:embed create-form.html
	createFormTemplate string
	CreateFormPath     httpath.Path = CollectionPath.Join("new")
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
	case mediatypes.HTML:
		output, err = h.bufferCreateForm(langTag, newFormData(userData, langTag), nil, ui.Banner{})
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		transport.InternalError(w, r, err, m.Escape())
		return
	}

	transport.SetHeaders(w.Header(), m.GetHeaders(responseType))
	etagWeak := conditional.GetEtagWeak(output)
	w.Header().Set("ETag", conditional.ETag(etagWeak))
	w.Header().Set("Link", m.Links(responseType, nil).String())
	if conditional.ETagMatchWeak(r.Header.Values("If-None-Match"), etagWeak) {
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
			Links:           metaCreateForm.Links(mediatypes.HTML, nil),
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
	w.Header().Set("Link", res.Links(mediatypes.Type{}, nil).String())
	transport.WriteNoBody(w, http.StatusNoContent)
}
