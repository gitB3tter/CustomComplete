package transport

import (
	"customcomplete/internal/i18n"
	"net/http"

	"golang.org/x/text/language"
)

// StatusText returns a localized description for HTTP status code in langTag,
// falling back to http.StatusText for codes without a localized mapping.
func StatusText(langTag language.Tag, code int) string {
	switch code {
	case http.StatusSeeOther:
		return i18n.Translate(langTag, i18n.HTTPRedirectSeeOther)
	case http.StatusNotModified:
		return i18n.Translate(langTag, i18n.HTTPNotModified)
	case http.StatusNotFound:
		return i18n.Translate(langTag, i18n.HTTPErrorNotFound)
	case http.StatusNotAcceptable:
		return i18n.Translate(langTag, i18n.HTTPErrorNotAcceptable)
	case http.StatusPreconditionFailed:
		return i18n.Translate(langTag, i18n.HTTPErrorPreconditionFailedDescription)
	case http.StatusRequestEntityTooLarge:
		return i18n.Translate(langTag, i18n.HTTPErrorContentTooLargeDescription)
	case http.StatusUnsupportedMediaType:
		return i18n.Translate(langTag, i18n.HTTPErrorUnsupportedMediaType)
	case http.StatusPreconditionRequired:
		return i18n.Translate(langTag, i18n.HTTPErrorPreconditionRequiredDescription)
	case http.StatusInternalServerError:
		return i18n.Translate(langTag, i18n.HTTPErrorInternalServerErrorMetaDescription)
	default:
		return http.StatusText(code)
	}
}
