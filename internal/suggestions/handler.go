package suggestions

import (
	"bufio"
	"customcomplete/internal/catalog"
	"customcomplete/internal/constraints"
	"customcomplete/internal/errs"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/store"
	"customcomplete/internal/textprocessing"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	"database/sql"
	_ "embed"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/text/language"
)

var (
	//go:embed suggestions.html
	tmpl string
)

const (
	limitDefault           = 5
	limitMax               = 100
	maxSuggestionsInHeader = 10
	// bump for changes that should affect the ETag
	version = 1
)

func Meta() (meta.Meta, error) {
	metaPath, err := meta.NewMetaPath(
		routes.SuggestionsPath,
		nil,
		i18n.T(i18n.NavigationSuggestions),
		i18n.T(i18n.HomeSuggestionsDescription),
		meta.Get{
			Responses: meta.Responses{
				{Type: mediatypes.HTML},
				{Type: mediatypes.LinksetJSON},
				{Type: mediatypes.Linkset},
			},
			CacheControl: meta.CacheNoCache,
		},
		meta.Links{
			meta.NewMetaLink(
				weblinking.Up,
				routes.RootPath,
				i18n.T(i18n.DocsDocHomeDescription),
			),
		},
		meta.MetaPathConfig{
			DocPath:  routes.DocsPath.Join("suggestions"),
			SpecPath: routes.DocsSpecsPath,
		},
	)
	if err != nil {
		return nil, err
	}
	return meta.Meta{routes.SuggestionsPath: metaPath}, nil
}

type handler struct {
	queries  queries
	template map[language.Tag]*template.Template
	meta     meta.Meta
}

func (h *handler) Register(mux *transport.Mux) {
	suggestions := h.meta.MustPath(routes.SuggestionsPath)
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
	metaOptions := h.meta.MustOptions(routes.SuggestionsPath, i18n.LangTagFromContext(r.Context()))
	transport.SetHeaders(w.Header(), metaOptions.Headers())
	w.Header().Set("Link", metaOptions.Links().String())
	transport.WriteNoBody(r.Context(), w, http.StatusNoContent)
}

type clientData struct {
	Text         string
	FilterTextID string
	Limit        int64
}

func (h *handler) suggest(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	T := i18n.Func(langTag)
	metaGet := h.meta.MustGet(routes.SuggestionsPath, langTag)
	responsetype, ok := transport.NegotiateOr406(w, r,
		metaGet.Escape(),
		metaGet.ResponseTypes(),
	)
	if !ok {
		return
	}
	metaGet = metaGet.WithResponseType(responsetype)

	var suggestions []string
	var err error

	clientData := clientData{
		Text:         r.URL.Query().Get("text"),
		FilterTextID: r.URL.Query().Get("textID"),
	}

	clientData.Limit, err = strconv.ParseInt(r.URL.Query().Get("limit"), 10, 0)
	if err != nil {
		clientData.Limit = limitDefault
	} else if clientData.Limit <= 0 {
		clientData.Limit = limitDefault
	} else if clientData.Limit > limitMax {
		clientData.Limit = limitMax
	}
	ctx, prefix, baseText := parseContext(clientData.Text)

	// limit + 2 prefix bounds + 1 docID
	args := make([]any, 0, len(ctx)+3)
	for _, ctxWord := range ctx {
		args = append(args, ctxWord)
	}

	title := T(i18n.NavigationSuggestions)
	var etagWeak transport.ETagWeak
	var docID *catalog.DocumentID
	filteredByTextID := len(clientData.FilterTextID) > 0
	if filteredByTextID {
		var docName constraints.Label
		docID, err = h.getDocID(clientData.FilterTextID, langTag)
		if err == nil {
			etagWeak, docName, err = h.getETagDoc(*docID, langTag, responsetype)
		}
		if err != nil {
			if errField, ok := errors.AsType[*errs.Field](err); ok {
				h.respondErrorTextID(w, r, metaGet, errField, clientData, title)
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
		etagWeak = transport.GetEtagWeak([]byte(state))
	}

	if transport.ETagMatchWeak(r.Header.Values("If-None-Match"), etagWeak) {
		transport.SetHeaders(w.Header(), metaGet.Headers())
		w.Header().Set("ETag", string(etagWeak))
		w.WriteHeader(http.StatusNotModified)
		return
	}

	hasPrefix := prefix != ""
	if hasPrefix {
		args = append(args, prefix, prefix+"\U0010ffff")
	}

	args = append(args, clientData.Limit)

	var rows *sql.Rows
	switch {
	case prefix == "" && filteredByTextID:
		rows, err = h.queries.nextWord.doc[len(ctx)].QueryContext(r.Context(), args...)
	case prefix == "" && !filteredByTextID:
		rows, err = h.queries.nextWord.all[len(ctx)].QueryContext(r.Context(), args...)
	case prefix != "" && filteredByTextID:
		rows, err = h.queries.autocomplete.doc[len(ctx)].QueryContext(r.Context(), args...)
	case prefix != "" && !filteredByTextID:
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

	self := weblinking.New(weblinking.Self, routes.SuggestionsPath.URL()).
		WithQuery(r.URL.Query()).
		WithTitle(title)
	altBase := weblinking.New(weblinking.Alternate, routes.SuggestionsPath.URL()).
		WithQuery(r.URL.Query())
	links := append(
		metaGet.Links(nil).Exclude(weblinking.Self, weblinking.Alternate),
		self,
	)
	links = append(links, weblinking.AlternatesFor(altBase, langTag, responsetype, i18n.SupportedLanguages, metaGet.ResponseTypes()...)...)
	suggestionLink := weblinking.New(weblinking.Item, routes.SuggestionsPath.URL())
	if docID != nil {
		suggestionLink = suggestionLink.WithQueryVal("textID", strconv.FormatInt(int64(*docID), 10))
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
	case mediatypes.HTML:
		output, err = h.bufferHTML(langTag, clientData, suggestions, false, "", pathBack(langTag, baseText, r.URL.Query()), title, false)
	case mediatypes.Linkset:
		output = []byte(links.Linkset())
	case mediatypes.LinksetJSON:
		output, err = links.MarshalJSON()
	}
	if err != nil {
		transport.InternalError(w, r, err, pathBack(langTag, baseText, r.URL.Query()))
		return
	}
	transport.SetHeaders(w.Header(), metaGet.Headers())
	if responsetype == mediatypes.HTML {
		linkHeader, _ := links.StringUpTo(weblinking.DefaultMaxHeaderBytes)
		w.Header().Set("Link", linkHeader)
	}
	w.Header().Set("ETag", string(etagWeak))
	transport.Write(r.Context(), w, output, responsetype, http.StatusOK)
}

func (h *handler) respondErrorTextID(w http.ResponseWriter, r *http.Request, metaGet meta.RequestGet, errField *errs.Field, uData clientData, title string) {
	langTag := i18n.LangTagFromContext(r.Context())
	T := i18n.Func(langTag)

	q := r.URL.Query()
	q.Del("textID")
	backLink := weblinking.New(weblinking.Up, routes.SuggestionsPath.URL()).
		WithQuery(q).
		WithTitle(T(i18n.SuggestionsBackToLast))

	responsetype := transport.ResolveErrorContentType(r)

	links := weblinking.Links{metaGet.Escape(), backLink}

	var output []byte
	var err error
	switch responsetype {
	case mediatypes.HTML:
		reason := T(i18n.SuggestionsFilterTextError) + errField.Reason
		output, err = h.bufferHTML(langTag, uData, []string{}, false, reason, backLink, title, false)
	case mediatypes.JSON, mediatypes.ProblemJSON:
		output, err = transport.ProblemFieldError(r.Context(), errs.Fields{*errField}, T(i18n.SuggestionsFilterTextError))
		if err == nil {
			links = append(
				links,
				weblinking.New(weblinking.DescribedBy, transport.ProblemErrorsPath.URL()).
					WithTitle(T(i18n.NavigationDocumentation)),
			)
		}
	case mediatypes.TextPlain:
		output = []byte(T(i18n.SuggestionsFilterTextError) + ":\n" + errField.Reason)
	}
	if err != nil {
		transport.InternalError(w, r, err, backLink)
		return
	}

	transport.SetErrorHeaders(w.Header())
	w.Header().Set("Link", links.String())
	transport.AddVaryOnce(w.Header(), "Accept")
	status := http.StatusUnprocessableEntity
	if errField.Code == errs.CodeConflict {
		status = http.StatusConflict
	}
	transport.Write(r.Context(), w, output, responsetype, status)
}

func (h *handler) respondNoTextsYet(w http.ResponseWriter, r *http.Request, metaGet meta.RequestGet, uData clientData, responsetype mediatypes.Type) {
	langTag := i18n.LangTagFromContext(r.Context())

	T := i18n.Func(langTag)

	links := metaGet.Links(nil)

	var output []byte
	var err error
	switch responsetype {
	case mediatypes.HTML:
		output, err = h.bufferHTML(langTag, uData, []string{}, false, "", metaGet.Escape(), T(i18n.NavigationSuggestions), true)
	case mediatypes.Linkset:
		output = []byte(links.Linkset())
	case mediatypes.LinksetJSON:
		output, err = links.MarshalJSON()
	}
	if err != nil {
		transport.InternalError(w, r, err, metaGet.Escape())
		return
	}
	transport.SetHeaders(w.Header(), metaGet.Headers())
	w.Header().Set("Link", links.String())
	transport.Write(r.Context(), w, output, responsetype, http.StatusOK)

}

func (h *handler) respondInternalErrorQuery(w http.ResponseWriter, r *http.Request, metaGet meta.RequestGet, errQuery error, uData clientData, baseText string, title string) {
	slog.WarnContext(r.Context(), "Internal Error: "+errQuery.Error())

	langTag := i18n.LangTagFromContext(r.Context())
	T := i18n.Func(langTag)

	backLink := pathBack(langTag, baseText, r.URL.Query())

	responsetype := transport.ResolveErrorContentType(r)

	var output []byte
	var err error
	switch responsetype {
	case mediatypes.HTML:
		output, err = h.bufferHTML(langTag, uData, []string{}, true, "", backLink, title, false)
	case mediatypes.JSON, mediatypes.ProblemJSON:
		output, err = transport.ProblemGeneric(T(i18n.SuggestionsError))
	case mediatypes.TextPlain:
		output = []byte(T(i18n.SuggestionsError))
	}
	if err != nil {
		transport.InternalError(w, r, err, backLink)
		return
	}
	transport.SetErrorHeaders(w.Header())
	w.Header().Set("Link", weblinking.Links{metaGet.Escape(), backLink}.String())
	transport.Write(r.Context(), w, output, responsetype, http.StatusInternalServerError)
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

func (h *handler) getDocID(rawID string, langTag language.Tag) (docID *catalog.DocumentID, err error) {
	T := i18n.Func(langTag)
	var id catalog.DocumentID
	id, err = catalog.ParseDocumentID(rawID)
	if err != nil {
		if errCoded, ok := errors.AsType[*errs.Coded](err); ok {
			var reason string
			switch errCoded.Code() {
			case errs.CodeType:
				reason = T(i18n.SuggestionsFilterTextWrongType)
			case errs.CodeMinimum:
				rawIDInt64, _ := strconv.ParseInt(rawID, 10, 64)
				reason = T(
					i18n.SuggestionsFilterTextMinimum,
					errs.ParamOr(*errCoded, errs.Limit, constraints.IdentifierMinimum),
					errs.ParamOr(*errCoded, errs.Actual, rawIDInt64),
				)
			}
			return docID, new(errs.FieldFromCoded("textID", *errCoded, T(i18n.SuggestionsFilterTextError)+" "+reason))
		}
	}
	docID = &id
	return
}

func (h *handler) getETagDoc(docID catalog.DocumentID, langTag language.Tag, responseType mediatypes.Type) (ETag transport.ETagWeak, docName constraints.Label, err error) {
	T := i18n.Func(langTag)
	var state string
	var status catalog.SourceStatus
	if err = h.queries.metaDoc.QueryRow(version, docID).Scan(&state, &status, &docName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", new(errs.FieldFromCoded("textID", errs.NotFound(), T(i18n.SuggestionsFilterTextError)+" "+T(i18n.SuggestionsFilterTextNotFound)))
		}
		return
	}
	var reason string
	switch status {
	case catalog.StatusComplete:
		return transport.GetEtagWeak([]byte([]byte(state + "|" + responseType.String() + "|" + langTag.String()))), docName, nil
	case catalog.StatusFailed:
		reason = T(i18n.SuggestionsFilterTextProcessingFailed)
	case catalog.StatusPending, catalog.StatusProcessing:
		reason = T(i18n.SuggestionsFilterTextProcessingIncomplete)
	}

	return "", "", new(errs.FieldFromCoded("textID", errs.Conflict(catalog.StatusComplete, status), reason))
}

func (h *handler) bufferHTML(langTag language.Tag, uData clientData, suggestions []string, hasErrorQuery bool, errMessage string, linkBack weblinking.Link, title string, NoTexts bool) ([]byte, error) {
	metaGet := h.meta.MustGet(routes.SuggestionsPath, langTag)

	return ui.BufferHTML(h.template[langTag], struct {
		Base ui.BaseDataHTML
		clientData
		Suggestions   []string
		InternalError bool
		Error         string
		LinkBack      weblinking.Link
		NoTexts       bool
	}{
		Base: ui.BaseDataHTML{
			Title:           title,
			MetaDescription: metaGet.Description(),
			Lang:            langTag,
			Breadcrumbs:     metaGet.Ancestors(),
		},
		clientData:    uData,
		Suggestions:   suggestions,
		InternalError: hasErrorQuery,
		Error:         errMessage,
		LinkBack:      linkBack,
		NoTexts:       NoTexts,
	})
}

func pathBack(langTag language.Tag, baseText string, query url.Values) weblinking.Link {
	out := weblinking.New(weblinking.Up, routes.SuggestionsPath.URL()).
		WithQueryVal("text", baseText).
		WithTitle(i18n.Translate(langTag, i18n.SuggestionsBackToLast))
	if query.Has("textID") {
		out = out.WithQueryVal("textID", query.Get("textID"))
	}
	return out
}
