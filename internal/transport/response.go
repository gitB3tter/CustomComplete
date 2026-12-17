package transport

import (
	"context"
	"customcomplete/internal/cache"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	"encoding/json"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/text/language"
)

func adjustServerOrder(supported mediatypes.Types, sent mediatypes.Type) (reordered mediatypes.Types) {
	lowPrio := mediatypes.Types{}
	for _, support := range supported {
		if sent.SharesSyntax(support) {
			reordered = append(reordered, support)
		} else {
			lowPrio = append(lowPrio, support)
		}
	}
	return append(reordered, lowPrio...)
}

// possible content types of error responses, in server preference order
var ErrorTypes = mediatypes.Types{
	mediatypes.HTML,
	mediatypes.ProblemJSON,
	mediatypes.JSON,
	mediatypes.TextPlain,
}

func ResolveErrorContentType(r *http.Request) mediatypes.Type {

	errorMediaTypes := append(mediatypes.Types{}, ErrorTypes...)

	requestType, errRequestType := mediatypes.ParseMediaType(r.Header.Get("Content-Type"))
	hasRequestType := errRequestType == nil
	if hasRequestType {
		errorMediaTypes = adjustServerOrder(errorMediaTypes, requestType)
	}
	requested := mediatypes.ParseAccept(r.Header.Values("Accept"))

	match, ok := errorMediaTypes.Negotiate(requested)
	if ok {
		return match
	}

	if hasRequestType && requestType.SharesSyntax(errorMediaTypes[0]) {
		return errorMediaTypes[0]
	}

	return mediatypes.TextPlain
}

func negotiate(r *http.Request, supported mediatypes.Types) (mediatypes.Type, bool) {
	requested := mediatypes.ParseAccept(r.Header.Values("Accept"))
	if requestType, err := mediatypes.ParseMediaType(r.Header.Get("Content-Type")); err == nil {
		supported = adjustServerOrder(supported, requestType)
	}
	return supported.Negotiate(requested)
}

func NegotiateOr406(w http.ResponseWriter, r *http.Request, escape weblinking.Link, supported mediatypes.Types) (mediatypes.Type, bool) {
	AddVaryOnce(w.Header(), "Accept")
	match, ok := negotiate(r, supported)
	if !ok {
		NotAcceptable(w, r, escape, supported)
		return mediatypes.Type{}, false
	}
	return match, true
}

func NegotiateMeta(w http.ResponseWriter, r *http.Request, m meta.Meta, pattern httpath.Pattern) (language.Tag, mediatypes.Type, weblinking.Link, bool) {
	langTag := i18n.LangTagFromContext(r.Context())
	escape := m.Escape(pattern, langTag)
	res := m.MustResource(pattern)
	responseType, ok := NegotiateOr406(w, r, escape, res.Get().ResponseTypes())
	return langTag, responseType, escape, ok
}

func NegotiateOrFallback(r *http.Request, supported mediatypes.Types) mediatypes.Type {
	if len(supported) == 0 {
		panic("transport.NegotiateOrFallback: supported media types empty")
	}
	requested := mediatypes.ParseAccept(r.Header.Values("Accept"))
	if requestType, err := mediatypes.ParseMediaType(r.Header.Get("Content-Type")); err == nil {
		supported = adjustServerOrder(supported, requestType)
	}
	if negotiated, ok := supported.Negotiate(requested); ok {
		return negotiated
	}
	return supported[0]
}

func RequireAccepts(mediaType mediatypes.Type, w http.ResponseWriter, r *http.Request, escape weblinking.Link) bool {
	_, ok := NegotiateOr406(w, r, escape, mediatypes.Types{mediaType})
	return ok
}

func ErrUnhandledMediaType(mt mediatypes.Type) error {
	return fmt.Errorf("unhandled negotiated media type: %s", mt)
}

// decides if the request should follow the PRG Pattern
func IsFullDocumentNavigation(r *http.Request) bool {

	// only relevant for state-changing requests
	if r.Method != http.MethodPost {
		return false
	}

	fetchDestination := r.Header.Get("Sec-Fetch-Dest")
	fetchMode := r.Header.Get("Sec-Fetch-Mode")
	// fetch metadata request headers indicate document navigation
	if strings.EqualFold(fetchDestination, "document") || strings.EqualFold(fetchMode, "navigate") {
		return true
	}
	// fetch metadata request headers exist but dont indicate document navigation
	if fetchDestination != "" || fetchMode != "" || r.Header.Get("Sec-Fetch-Site") != "" {
		return false
	}

	// document navigation doesnt send "Prefer"-header
	if r.Header.Get("Prefer") != "" {
		return false
	}

	// document navigation doesnt send "If-Match"-header
	if r.Header.Get("If-Match") != "" {
		return false
	}

	// html form submission is either url-encoded or multipart form-data
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "application/x-www-form-urlencoded" && mediaType != "multipart/form-data" {
		return false
	}

	// explicit custom header setting via js
	if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
		return false
	}

	// client explicitly (not just via wildcard) accepts problem json
	requested := mediatypes.ParseAccept(r.Header.Values("Accept"))
	if requested.ExplicitlyAccepts(mediatypes.ProblemJSON) {
		return false
	}

	// client doesnt prioritize html
	match, ok := mediatypes.Types{mediatypes.JSON, mediatypes.TextPlain, mediatypes.HTML}.Negotiate(requested)
	if !ok || match != mediatypes.HTML {
		return false
	}

	// assume full document navigation as fallback
	return true
}

func SetErrorHeaders(header http.Header) {
	header.Set("Cache-Control", cache.NoStore.String())
	header.Del("ETag")
	AddVaryOnce(header, "Accept")
	AddVaryOnce(header, "Accept-Language")
}

// requires negotiated type to be html
func SeeOther(w http.ResponseWriter, r *http.Request, location httpath.Path, message string) {

	ctx := r.Context()
	langtag := i18n.LangTagFromContext(ctx)

	w.Header().Set("Location", location.String())

	var err error
	var body []byte

	body, err = ui.SeeOtherHTML(langtag, message, location)
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to buffer template 303", slog.Any("error", err))
		http.Redirect(w, r, location.String(), http.StatusSeeOther)
		return
	}

	Write(ctx, w, body, mediatypes.HTML, http.StatusSeeOther)
}

func BadRequest(w http.ResponseWriter, r *http.Request, detail string, escape weblinking.Link) {
	WriteError(w, r,
		http.StatusBadRequest,
		ProblemGeneric(detail),
		weblinking.Links{escape},
		func(langTag language.Tag) ([]byte, error) {
			return ui.BadRequestHTML(langTag, escape, detail)
		})
}

func BodyNotAllowed(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	escapeHome := weblinking.New(weblinking.Up, routes.RootPath.URL()).WithTitle(i18n.Translate(langTag, i18n.NavigationHome))

	WriteError(w, r,
		http.StatusBadRequest,
		ProblemGeneric(i18n.Translate(langTag, i18n.HTTPErrorRequestBodyNotAllowed)),
		weblinking.Links{escapeHome},
		func(langTag language.Tag) ([]byte, error) {
			return ui.RequestBodyNotAllowedHTML(langTag, escapeHome)
		})
}

func NotFound(w http.ResponseWriter, r *http.Request, escape weblinking.Link) {
	T := i18n.TranslateFuncFromContext(r.Context())
	WriteError(w, r,
		http.StatusNotFound,
		ProblemGeneric(T(i18n.HTTPErrorNotFound)+". "+T(i18n.HTTPErrorNotFoundDescription)),
		weblinking.Links{escape},
		func(langTag language.Tag) ([]byte, error) {
			return ui.NotFoundHTML(langTag, escape)
		})
}

func NotAcceptable(w http.ResponseWriter, r *http.Request, escape weblinking.Link, supported mediatypes.Types) {
	T := i18n.TranslateFuncFromContext(r.Context())
	WriteError(w, r,
		http.StatusNotAcceptable,
		ProblemGeneric(T(i18n.HTTPErrorNotAcceptableDescription)+" "+T(i18n.HTTPErrorNotAcceptableAvailable, supported)),
		weblinking.Links{escape},
		func(langTag language.Tag) ([]byte, error) {
			return ui.NotAcceptableHTML(langTag, escape, supported)
		})
}

func ContentTooLarge(w http.ResponseWriter, r *http.Request, limiFmt string, escape weblinking.Link) {
	T := i18n.TranslateFuncFromContext(r.Context())

	WriteError(w, r,
		http.StatusRequestEntityTooLarge,
		ProblemGeneric(T(i18n.HTTPErrorContentTooLargeDescription)+" "+T(i18n.HTTPErrorContentTooLargeMaxSize, limiFmt)),
		weblinking.Links{escape},
		func(langTag language.Tag) ([]byte, error) {
			return ui.ContentTooLargeHTML(langTag, limiFmt, escape)
		})
}

func UnsupportedMediatype(w http.ResponseWriter, r *http.Request, escape weblinking.Link, sent mediatypes.Type, supported mediatypes.Types) {
	switch r.Method {
	case http.MethodPost:
		w.Header().Set("Accept-Post", supported.String())
	case http.MethodPatch:
		w.Header().Set("Accept-Patch", supported.String())
	}

	T := i18n.TranslateFuncFromContext(r.Context())

	WriteError(w, r,
		http.StatusUnsupportedMediaType,
		ProblemGeneric(T(i18n.HTTPErrorUnsupportedMediaTypeDescription, sent, supported)),
		weblinking.Links{escape},
		func(langTag language.Tag) ([]byte, error) {
			return ui.UnsupportedMediaTypeHTML(langTag, escape, sent, supported)
		})
}

func InternalError(w http.ResponseWriter, r *http.Request, err error, escape weblinking.Link) {
	slog.WarnContext(r.Context(), "Internal Error", slog.Any("error", err.Error()))

	T := i18n.TranslateFuncFromContext(r.Context())

	WriteError(w, r,
		http.StatusInternalServerError,
		ProblemGeneric(T(i18n.CommonErrorService)+". "+T(i18n.HTTPErrorInternalServerErrorTryAgain)),
		weblinking.Links{escape},
		func(langTag language.Tag) ([]byte, error) {
			return ui.InternalServerErrorHTML(langTag, escape)
		})
}

// WriteError negotiates an error response (HTML, ProblemJSON/JSON, or TextPlain)
// and writes headers and body. htmlFn must be non-nil.
func WriteError(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	problem Problem,
	links weblinking.Links,
	htmlFn func(language.Tag) ([]byte, error),
) {
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)
	responseType := ResolveErrorContentType(r)

	var (
		body []byte
		err  error
	)
	switch responseType {
	case mediatypes.HTML:
		body, err = htmlFn(langTag)
	case mediatypes.ProblemJSON, mediatypes.JSON:
		body, err = json.Marshal(problem)
	default:
		responseType = mediatypes.TextPlain
		body = []byte(problem.PlainText(status, langTag))
	}
	if err != nil {
		slog.ErrorContext(ctx, "failed to render error response", slog.Int("status", status), slog.Any("err", err))
		w.Header().Del("Link")
		SetErrorHeaders(w.Header())
		http.Error(w, problem.PlainText(status, langTag), status)
		return
	}

	outLinks := make(weblinking.Links, 0, len(links)+1)
	for _, l := range links {
		if !l.IsZero() {
			outLinks = append(outLinks, l)
		}
	}
	if responseType == mediatypes.ProblemJSON || responseType == mediatypes.JSON {
		outLinks = append(outLinks, problem.DescribedBy(langTag))
	}

	h := w.Header()
	SetErrorHeaders(h)
	if len(outLinks) > 0 {
		h.Set("Link", outLinks.String())
	} else {
		h.Del("Link")
	}

	Write(ctx, w, body, responseType, status)
}

func Write(ctx context.Context, w http.ResponseWriter, output []byte, responseType mediatypes.Type, status int) {
	w.Header().Set("Content-Type", responseType.String())
	w.Header().Set("Content-Length", strconv.Itoa(len(output)))
	w.WriteHeader(status)
	if _, err := w.Write(output); err != nil && err != http.ErrBodyNotAllowed {
		slog.WarnContext(ctx, "could not write")
	}
}

func WriteNoBody(w http.ResponseWriter, status int) {
	w.Header().Del("Content-Type")
	w.Header().Del("Content-Language")
	w.WriteHeader(status)
}
