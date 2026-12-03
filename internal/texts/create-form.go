package texts

import (
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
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

	langTag := i18n.LangTagFromContext(r.Context())
	metaGet := h.meta.MustGet(CreateFormPath, langTag)

	responseType, proceed := transport.NegotiateOr406(w, r,
		metaGet.Escape(), metaGet.ResponseTypes())
	if !proceed {
		return
	}
	metaGet = metaGet.WithResponseType(responseType)

	userData := FormUserData{}
	if text := r.URL.Query().Get("text"); text != "" {
		userData.Source = textField
		userData.Text = text
	}

	var output []byte
	var err error
	switch responseType {
	case mediatypes.HTML:
		output, err = h.bufferCreateForm(langTag, newFormData(userData, nil, langTag))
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
	w.Header().Set("Link", metaGet.Links(nil).String())
	if transport.ETagMatchWeak(r.Header.Values("If-None-Match"), etagWeak) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	transport.Write(r.Context(), w, output, responseType, http.StatusOK)
}

func (h *handler) bufferCreateForm(langTag language.Tag, formdata formData) ([]byte, error) {

	metaGet := h.meta.MustGet(CreateFormPath, langTag)

	var output []byte
	var err error
	if output, err = ui.BufferHTML(h.createFormTemplate[langTag], struct {
		Base ui.BaseDataHTML
		formData
	}{
		Base: ui.BaseDataHTML{
			Title:           metaGet.Title(),
			MetaDescription: metaGet.Description(),
			Lang:            langTag,
			NoIndex:         true,
			HasError:        len(formdata.Errors) > 0,
			Back:            metaGet.Escape(),
		},
		formData: formdata,
	}); err != nil {
		return nil, err
	}

	return output, nil
}

func (h *handler) createFormOptions(w http.ResponseWriter, r *http.Request) {
	metaOptions := h.meta.MustOptions(CreateFormPath, i18n.LangTagFromContext(r.Context()))
	transport.SetHeaders(w.Header(), metaOptions.Headers())
	w.Header().Set("Link", metaOptions.Links().String())
	transport.WriteNoBody(r.Context(), w, http.StatusNoContent)
}
