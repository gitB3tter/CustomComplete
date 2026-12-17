package suggestions

import (
	"bufio"
	"customcomplete/internal/cache"
	"customcomplete/internal/catalog"
	"customcomplete/internal/constraints"
	"customcomplete/internal/errs"
	"customcomplete/internal/i18n"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"customcomplete/internal/store"
	"customcomplete/internal/textprocessing"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"database/sql"
	_ "embed"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/conditional"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

var (
	//go:embed suggestions.html
	tmpl string
)

const (
	limitDefault int64 = 5
	limitMax     int64 = 100
	// bump for changes that should affect the ETag
	version = 1
)

func Meta() (meta.Resources, error) {
	metaPath, err := meta.NewResource(
		routes.SuggestionsPath,
		nil,
		i18n.T(i18n.NavigationSuggestions),
		i18n.T(i18n.HomeSuggestionsDescription),
		meta.Get{
			Responses: meta.Responses{
				{Type: mediatype.HTML},
				{Type: mediatype.LinksetJSON},
				{Type: mediatype.Linkset},
			},
			CacheControl: cache.NoCache,
			QueryParams: []meta.QueryParam{
				{
					Name:        "text",
					Schema:      schema.New(schema.String),
					Description: i18n.T(i18n.DocsQuerySuggestionsText),
				},
				{
					Name:        "source",
					Schema:      schema.From(routepath.Path{}),
					Description: i18n.T(i18n.DocsQuerySuggestionsSource),
					Accepts:     []routepath.Pattern{routes.TextsItemPattern},
				},
				{
					Name:        "limit",
					Schema:      schema.New(schema.Integer).WithMinimum(1).WithMaximum(limitMax).WithDefault(limitDefault),
					Description: i18n.T(i18n.DocsQuerySuggestionsLimit),
				},
				{
					Name:        "next",
					Schema:      schema.New(schema.String),
					Description: i18n.T(i18n.DocsQuerySuggestionsNext),
				},
			},
			Errors: map[int]meta.Error{
				http.StatusConflict: {
					Schema:      transport.ProblemErrorsPath,
					Description: i18n.T(i18n.DocsSuggestionsConflictDescription),
				},
			},
		},
		meta.Links{
			meta.NewMetaLink(
				weblinking.Up,
				routes.RootPath,
				i18n.T(i18n.DocsDocHomeDescription),
			),
		},
		meta.ResourceConfig{
			DocPath: routes.DocsPath.MustJoin("suggestions"),
		},
	)
	if err != nil {
		return nil, err
	}
	return meta.Resources{routes.SuggestionsPath: metaPath}, nil
}

type handler struct {
	queries  queries
	template map[language.Tag]*template.Template
	meta     meta.Meta
}

func (h *handler) Register(mux *transport.Mux) {
	suggestions := h.meta.MustResource(routes.SuggestionsPath)
	mux.HandleOptions(suggestions, h.options)
	mux.HandleGet(suggestions, redirectCanonical(h.suggest))
}

func NewHandler(db store.Read, baseTemplates *ui.BaseTemplates, m meta.Meta) (h *handler, err error) {
	h = &handler{meta: m}
	if h.queries, err = prepareQueries(db); err != nil {
		return
	}
	h.template, err = baseTemplates.BuildHTML(tmpl)
	return
}

func (h *handler) options(w http.ResponseWriter, r *http.Request) {
	res := h.meta.Must(routes.SuggestionsPath, i18n.LangTagFromContext(r.Context()), nil)
	transport.SetHeaders(w.Header(), res.OptionsHeaders())
	w.Header().Set("Link", res.Links(mediatype.Type{}, nil).String())
	transport.WriteNoBody(w, http.StatusNoContent)
}

type clientData struct {
	Text         string
	FilterSource string
	Limit        int64
}

func (h *handler) suggest(w http.ResponseWriter, r *http.Request) {
	langTag, responsetype, _, ok := transport.NegotiateMeta(w, r, h.meta, routes.SuggestionsPath)
	if !ok {
		return
	}
	T := i18n.Func(langTag)
	metaGet := h.meta.Must(routes.SuggestionsPath, langTag, nil)

	var suggestions []string
	var err error

	q := r.URL.Query()
	clientData := clientData{
		Text:         metaGet.QueryString(q, "text"),
		FilterSource: metaGet.QueryString(q, "source"),
		Limit:        limitDefault,
	}
	title := T(i18n.NavigationSuggestions)

	limit, err := metaGet.QueryInt(q, "limit")
	if err != nil {
		errCoded, ok := errors.AsType[*errs.Coded](err)
		if !ok {
			_, _, baseText := parseContext(clientData.Text)
			h.respondInternalErrorQuery(w, r, metaGet, err, clientData, baseText, title)
			return
		}
		errField := mapLimitError(langTag, *errCoded)
		h.respondQueryError(w, r, metaGet, &errField, T(i18n.SuggestionsLimitError), "limit", clientData, title)
		return
	}
	clientData.Limit = limit

	ctx, prefix, baseText := parseContext(clientData.Text)

	// limit + 2 prefix bounds + 1 docID
	args := make([]any, 0, len(ctx)+3)
	for _, ctxWord := range ctx {
		args = append(args, ctxWord)
	}

	var etagWeak conditional.WeakETag
	var docID *catalog.DocumentID
	filteredBySource := metaGet.HasQueryParam(q, "source")
	if filteredBySource {
		var docName constraints.Label
		docID, err = parseSource(metaGet, q, langTag)
		if err == nil {
			etagWeak, docName, err = h.getETagDoc(*docID, langTag, responsetype)
		}
		if err != nil {
			if errField, ok := errors.AsType[*errs.Field](err); ok {
				h.respondQueryError(w, r, metaGet, errField, T(i18n.SuggestionsFilterTextError), "source", clientData, title)
				return
			}
			h.respondInternalErrorQuery(w, r, metaGet, err, clientData, baseText, title)
			return
		}
		args = append(args, *docID)
		title = T(i18n.SuggestionsTitleFilteredTextID, docName)
	} else {
		var state string
		if err = h.queries.eTagAll.QueryRow(version).Scan(&state); err != nil {
			h.respondInternalErrorQuery(w, r, metaGet, err, clientData, baseText, title)
			return
		}
		etagWeak = conditional.WeakETagFromBytes([]byte(state + "|" + responsetype.String() + "|" + langTag.String()))
	}

	if conditional.IfNoneMatch(r.Header.Values("If-None-Match"), etagWeak) {
		transport.SetHeaders(w.Header(), metaGet.GetHeaders(responsetype))
		w.Header().Set("ETag", etagWeak.String())
		links, _ := metaGet.Links(mediatype.Type{}, nil).StringUpTo(weblinking.DefaultMaxHeaderBytes)
		w.Header().Set("Link", links)
		transport.WriteNoBody(w, http.StatusNotModified)
		return
	}

	hasPrefix := prefix != ""
	if hasPrefix {
		args = append(args, prefix, prefix+"\U0010ffff")
	}

	args = append(args, clientData.Limit)

	var rows *sql.Rows
	switch {
	case prefix == "" && filteredBySource:
		rows, err = h.queries.nextWord.doc[len(ctx)].QueryContext(r.Context(), args...)
	case prefix == "" && !filteredBySource:
		rows, err = h.queries.nextWord.all[len(ctx)].QueryContext(r.Context(), args...)
	case prefix != "" && filteredBySource:
		rows, err = h.queries.autocomplete.doc[len(ctx)].QueryContext(r.Context(), args...)
	case prefix != "" && !filteredBySource:
		rows, err = h.queries.autocomplete.all[len(ctx)].QueryContext(r.Context(), args...)
	}
	if err != nil {
		h.respondInternalErrorQuery(w, r, metaGet, err, clientData, baseText, title)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var suggestion string
		if err := rows.Scan(&suggestion); err != nil {
			h.respondInternalErrorQuery(w, r, metaGet, err, clientData, baseText, title)
			return
		}
		suggestions = append(suggestions, suggestion)
	}
	if err := rows.Err(); err != nil {
		h.respondInternalErrorQuery(w, r, metaGet, err, clientData, baseText, title)
		return
	}

	if len(suggestions) == 0 && len(ctx) == 0 && prefix == "" {
		h.respondNoTextsYet(w, r, metaGet, clientData, responsetype)
		return
	}

	baseLinks := suggestionBaseLinks(metaGet, q, langTag, responsetype, title)
	links := slices.Clone(baseLinks)
	suggestionLink := weblinking.New(weblinking.Item, routes.SuggestionsPath.URL())
	if docID != nil {
		if sourcePath, err := routes.TextsItemPattern.Expand(map[routepath.Param]string{
			routes.TextIDParam: strconv.FormatInt(int64(*docID), 10),
		}); err == nil {
			suggestionLink = suggestionLink.WithQueryVal("source", sourcePath.String())
		}
	}
	for _, suggestion := range suggestions {
		links = append(
			links,
			suggestionLink.WithQueryVal("text", baseText+suggestion+" ").
				WithTitle(suggestion),
		)
	}

	var output []byte
	switch responsetype {
	case mediatype.HTML:
		output, err = h.bufferHTML(langTag, clientData, suggestions, title, nil, ui.Banner{}, links.Exclude(weblinking.Item))
	case mediatype.Linkset:
		output = []byte(links.Linkset())
	case mediatype.LinksetJSON:
		output, err = links.MarshalJSON()
	default:
		panic(transport.ErrUnhandledMediaType(responsetype))
	}
	if err != nil {
		transport.InternalError(w, r, err, pathBack(langTag, baseText, r.URL.Query()))
		return
	}
	transport.SetHeaders(w.Header(), metaGet.GetHeaders(responsetype))
	var linkHeader string
	if responsetype == mediatype.HTML {
		linkHeader, _ = links.StringUpTo(weblinking.DefaultMaxHeaderBytes)
	} else {
		linkHeader, _ = baseLinks.StringUpTo(weblinking.DefaultMaxHeaderBytes)
	}
	if linkHeader != "" {
		w.Header().Set("Link", linkHeader)
	}
	w.Header().Set("ETag", etagWeak.String())
	transport.Write(r.Context(), w, output, responsetype, http.StatusOK)
}

func (h *handler) respondQueryError(
	w http.ResponseWriter,
	r *http.Request,
	metaGet meta.Instance,
	errField *errs.Field,
	detail string,
	delParam string,
	uData clientData,
	title string,
) {
	langTag := i18n.LangTagFromContext(r.Context())
	T := i18n.Func(langTag)

	q := r.URL.Query()
	q.Del(delParam)
	backLink := weblinking.New(weblinking.Up, routes.SuggestionsPath.URL()).
		WithQuery(q).
		WithTitle(T(i18n.SuggestionsBackToLast))

	status := http.StatusUnprocessableEntity
	if errField.Code == errs.CodeConflict {
		status = http.StatusConflict
	}

	transport.WriteError(
		w, r,
		status,
		transport.ProblemFieldError(langTag, errs.Fields{*errField}, detail),
		weblinking.Links{metaGet.Escape(), backLink},
		func(langTag language.Tag) ([]byte, error) {
			return h.bufferHTML(
				langTag,
				uData,
				nil,
				title,
				ui.Errors{{Message: detail + ": " + errField.Reason + ".", Link: backLink}},
				ui.Banner{},
				nil,
			)
		},
	)
}

func mapLimitError(langTag language.Tag, errCoded errs.Coded) errs.Field {
	T := i18n.Func(langTag)
	var reason string
	switch errCoded.Code() {
	case errs.CodeType:
		reason = T(i18n.SuggestionsLimitWrongType)
	case errs.CodeMinimum:
		reason = T(i18n.SuggestionsLimitMinimum, errs.ParamOr(errCoded, errs.Limit, int64(1)), errs.ParamOr(errCoded, errs.Actual, int64(0)))
	case errs.CodeMaximum:
		reason = T(i18n.SuggestionsLimitMaximum, errs.ParamOr(errCoded, errs.Limit, limitMax), errs.ParamOr(errCoded, errs.Actual, int64(0)))
	default:
		reason = T(i18n.CommonErrorUnknown)
	}
	return errs.FieldFromCoded("limit", errCoded, reason)
}

func (h *handler) respondNoTextsYet(w http.ResponseWriter, r *http.Request, metaGet meta.Instance, uData clientData, responsetype mediatype.Type) {
	langTag := i18n.LangTagFromContext(r.Context())

	T := i18n.Func(langTag)

	links := metaGet.Links(responsetype, nil)

	var output []byte
	var err error
	switch responsetype {
	case mediatype.HTML:
		banner := ui.Banner{
			Kind:    ui.BannerInfo,
			Message: T(i18n.SuggestionsNoTexts) + ".",
			Link: weblinking.New("", routes.TextsCollectionPath.MustJoin("new").URL()).
				WithTitle(T(i18n.NavigationTextsCreateForm)),
		}
		output, err = h.bufferHTML(langTag, uData, nil, T(i18n.NavigationSuggestions), nil, banner, links)
	case mediatype.Linkset:
		output = []byte(links.Linkset())
	case mediatype.LinksetJSON:
		output, err = links.MarshalJSON()
	default:
		panic(transport.ErrUnhandledMediaType(responsetype))
	}
	if err != nil {
		transport.InternalError(w, r, err, metaGet.Escape())
		return
	}
	transport.SetHeaders(w.Header(), metaGet.GetHeaders(responsetype))
	w.Header().Set("Link", links.String())
	w.Header().Set("ETag", conditional.WeakETagFromBytes(output).String())
	transport.Write(r.Context(), w, output, responsetype, http.StatusOK)
}

func (h *handler) respondInternalErrorQuery(w http.ResponseWriter, r *http.Request, metaGet meta.Instance, errQuery error, uData clientData, baseText string, title string) {
	slog.WarnContext(r.Context(), "Internal Error", slog.Any("error", errQuery))

	langTag := i18n.LangTagFromContext(r.Context())
	T := i18n.Func(langTag)

	backLink := pathBack(langTag, baseText, r.URL.Query())
	detail := T(i18n.SuggestionsError)

	transport.WriteError(
		w, r,
		http.StatusInternalServerError,
		transport.ProblemGeneric(detail),
		weblinking.Links{metaGet.Escape(), backLink},
		func(langTag language.Tag) ([]byte, error) {
			return h.bufferHTML(
				langTag,
				uData,
				nil,
				title,
				nil,
				ui.Banner{
					Kind:    ui.BannerError,
					Message: detail + ".",
					Link:    backLink,
				},
				nil,
			)
		},
	)
}

func parseContext(text string) (context []string, prefix string, baseText string) {

	scanner := bufio.NewScanner(strings.NewReader(text))
	scanner.Split(textprocessing.ScanNormalizedWords)

	var words []string
	var lastRaw string
	for scanner.Scan() {
		lastRaw = scanner.Text()
		words = append(words, textprocessing.NFKCFold(scanner.Text()))
	}
	if len(words) == 0 {
		return nil, "", text
	}

	if strings.HasSuffix(text, lastRaw) {
		prefix = words[len(words)-1]
		words = words[:len(words)-1]
		baseText = text[:len(text)-len(lastRaw)]
	} else {
		baseText = text
	}

	if len(words) > maxContextWords {
		words = words[len(words)-maxContextWords:]
	}

	return words, prefix, baseText
}

func parseSource(metaGet meta.Instance, q url.Values, langTag language.Tag) (*catalog.DocumentID, error) {
	T := i18n.Func(langTag)
	invalidErr := func() error {
		return new(errs.FieldFromCoded("source", errs.Invalid(nil), T(i18n.SuggestionsFilterSourceInvalid)))
	}
	_, params, ok := metaGet.MatchQueryParam(q, "source")
	if !ok {
		return nil, invalidErr()
	}
	id, err := catalog.ParseDocumentID(params[routes.TextIDParam])
	if err != nil {
		return nil, invalidErr()
	}
	return &id, nil
}

func (h *handler) getETagDoc(docID catalog.DocumentID, langTag language.Tag, responseType mediatype.Type) (ETag conditional.WeakETag, docName constraints.Label, err error) {
	T := i18n.Func(langTag)
	var state string
	var status catalog.SourceStatus
	if err = h.queries.metaDoc.QueryRow(version, docID).Scan(&state, &status, &docName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", new(errs.FieldFromCoded("source", errs.NotFound(), T(i18n.SuggestionsFilterTextNotFound)))
		}
		return
	}
	var reason string
	switch status {
	case catalog.StatusComplete:
		return conditional.WeakETagFromBytes([]byte(state + "|" + responseType.String() + "|" + langTag.String())), docName, nil
	case catalog.StatusFailed:
		reason = T(i18n.SuggestionsFilterTextProcessingFailed)
	case catalog.StatusPending, catalog.StatusProcessing:
		reason = T(i18n.SuggestionsFilterTextProcessingIncomplete)
	}

	return "", "", new(errs.FieldFromCoded("source", errs.Conflict(catalog.StatusComplete, status), reason))
}

func (h *handler) bufferHTML(
	langTag language.Tag,
	uData clientData,
	suggestions []string,
	title string,
	errsUI ui.Errors,
	banner ui.Banner,
	links weblinking.Links,
) ([]byte, error) {
	metaGet := h.meta.Must(routes.SuggestionsPath, langTag, nil)

	return ui.BufferHTML(h.template[langTag], struct {
		Base ui.BaseDataHTML
		clientData
		Suggestions []string
	}{
		Base: ui.BaseDataHTML{
			Title:           title,
			MetaDescription: metaGet.Description(),
			Lang:            langTag,
			Banner:          banner,
			Errors:          errsUI,
			Breadcrumbs:     metaGet.Ancestors(),
			Links:           links,
		},
		clientData:  uData,
		Suggestions: suggestions,
	})
}

func pathBack(langTag language.Tag, baseText string, query url.Values) weblinking.Link {
	out := weblinking.New(weblinking.Up, routes.SuggestionsPath.URL()).
		WithQueryVal("text", baseText).
		WithTitle(i18n.Translate(langTag, i18n.SuggestionsBackToLast))
	if query.Has("source") {
		out = out.WithQueryVal("source", query.Get("source"))
	}
	return out
}

func suggestionBaseLinks(metaGet meta.Instance, q url.Values, langTag language.Tag, responseType mediatype.Type, title string) weblinking.Links {
	self := weblinking.New(weblinking.Self, routes.SuggestionsPath.URL()).
		WithQuery(q).
		WithTitle(title)
	altBase := weblinking.New(weblinking.Alternate, routes.SuggestionsPath.URL()).
		WithQuery(q)
	links := append(
		metaGet.Links(responseType, nil).Exclude(weblinking.Self, weblinking.Alternate),
		self,
	)
	return append(links, weblinking.AlternatesFor(altBase, langTag, responseType, i18n.SupportedLanguages, metaGet.ResponseTypes()...)...)
}
