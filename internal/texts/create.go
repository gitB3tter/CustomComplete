package texts

import (
	"customcomplete/internal/catalog"
	"customcomplete/internal/conditional"
	"customcomplete/internal/constraints"
	"customcomplete/internal/errs"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/schema"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"golang.org/x/text/language"
)

var CreateSchemaPath httpath.Path = schemaPath.Join("create")

func createSchema(langTag language.Tag) schema.Root {
	T := i18n.Func(langTag)

	return schema.NewRoot(CreateSchemaPath, map[string]schema.Schema{
		nameField: nameSchema(langTag),
	}).
		WithOptional(map[string]schema.Schema{
			textField: textSchema(langTag),
			fileField: fileSchema(langTag),
		}).
		WithAdditionalProperties().
		WithOneOf(
			schema.Schema{
				Title:    T(i18n.TextsCreateFormChoiceText),
				Required: []string{textField},
				Not:      &schema.Schema{Required: []string{fileField}},
			},
			schema.Schema{
				Title:    T(i18n.TextsCreateFormChoiceFile),
				Required: []string{fileField},
				Not:      &schema.Schema{Required: []string{textField}},
			},
		).
		WithTitle(T(i18n.NavigationTextsCreateForm))
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	col := h.meta.Must(CollectionPath, langTag, nil)
	escape := col.Link(weblinking.Collection)

	allowedSources := sources{text, file}
	userData, filename, contents, errSource, proceed := parseMultipartFormOrRespond(w, r, langTag, escape, allowedSources)
	if !proceed {
		return
	}

	respondInternalError := func(err error) {
		slog.ErrorContext(r.Context(), "create text failed", slog.Any("err", err))
		detail := i18n.Translate(langTag, i18n.TextsCreateError)
		transport.WriteError(
			w, r,
			http.StatusInternalServerError,
			transport.ProblemGeneric(detail),
			weblinking.Links{escape},
			func(langTag language.Tag) ([]byte, error) {
				return h.bufferCreateForm(
					langTag,
					newFormData(userData, langTag),
					nil,
					ui.Banner{Kind: ui.BannerError, Message: detail},
				)
			},
		)
	}

	var srcContents catalog.SourceContents
	var err error
	var errsField errs.Fields
	if errSource != nil {
		errCoded, ok := errors.AsType[*errs.Coded](errSource)
		if !ok {
			respondInternalError(errSource)
			return
		}
		errsField.AddCoded(sourceField, *errCoded, i18n.Translate(langTag, i18n.TextsCreateFormUnselected))
	} else {
		if srcContents, err = catalog.ParseSourceContents(contents); err != nil {
			errCoded, ok := errors.AsType[*errs.Coded](err)
			if !ok {
				respondInternalError(err)
				return
			}
			errsField = append(errsField, mapSourceContentsError(langTag, allowedSources, userData.Source, *errCoded))
		}
	}

	var docName constraints.Label
	if docName, err = constraints.ParseLabel(userData.Name); err != nil {
		errCoded, ok := errors.AsType[*errs.Coded](err)
		if !ok {
			respondInternalError(err)
			return
		}
		errsField = append(errsField, mapNameError(langTag, *errCoded))
	}

	if len(errsField) > 0 {
		transport.WriteError(
			w, r,
			http.StatusUnprocessableEntity,
			transport.ProblemFieldError(langTag, errsField, ""),
			weblinking.Links{escape},
			func(langTag language.Tag) ([]byte, error) {
				return h.bufferCreateForm(
					langTag,
					newFormData(userData, langTag),
					newFormErrors(errsField, userData.Source, langTag),
					ui.Banner{},
				)
			},
		)
		return
	}

	doc, docID, err := h.service.CreateDocument(docName, deriveFilename(docName, filename, contents), srcContents)
	if err != nil {
		respondInternalError(err)
		return
	}

	item := h.meta.Must(ItemPathPattern, langTag, itemParams(docID))
	itemPath := item.Path()

	if transport.IsFullDocumentNavigation(r) {
		setFlash(w, itemPath, flashCreated)
		transport.SeeOther(w, r, itemPath, col.ModifiedSuccess())
		return
	}

	prefs := col.PostPreferences(r.Header)
	if prefs.Has(meta.ReturnMinimal) {
		if mediatypes.ParseAccept(r.Header.Values("Accept")).ExplicitlyAccepts(mediatypes.HTML) {
			setFlash(w, itemPath, flashCreated)
		}
		transport.SetHeaders(w.Header(), col.PostHeaders(mediatypes.Type{}, itemPath, meta.ReturnMinimal))
		w.Header().Set("Link", itemLinksWithSearch(item, mediatypes.Type{}, langTag, doc).String())
		transport.WriteNoBody(w, col.PostSuccessStatus())
		return
	}

	responseType := transport.NegotiateOrFallback(r, item.ResponseTypes())
	var applied meta.Preferences
	if prefs.Has(meta.ReturnRepresentation) {
		applied = append(applied, meta.ReturnRepresentation)
	}

	var output []byte
	switch responseType {
	case mediatypes.HTML:
		if output, err = h.bufferItemHTML(langTag, docID, doc, nil, ui.Banner{}); err == nil {
			w.Header().Set("ETag", conditional.ETag(conditional.GetEtagWeak(output)))
		}
	case mediatypes.JSON:
		if output, err = json.Marshal(newItemData(doc)); err == nil {
			w.Header().Set("ETag", conditional.ETag(itemETagStrong(doc)))
		}
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		respondRenderError(w, r, err, i18n.Translate(langTag, i18n.TextsCreateRenderError), item.Link(weblinking.About).WithTitle(string(doc.Name)))
		return
	}

	transport.SetHeaders(w.Header(), col.PostHeaders(responseType, itemPath, applied...))
	w.Header().Set("Link", itemLinksWithSearch(item, responseType, langTag, doc).String())
	transport.Write(r.Context(), w, output, responseType, col.PostSuccessStatus())
}
