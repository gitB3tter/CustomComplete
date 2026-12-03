package texts

import (
	"customcomplete/internal/catalog"
	"customcomplete/internal/constraints"
	"customcomplete/internal/errs"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/schema"
	"customcomplete/internal/transport"
	"customcomplete/internal/weblinking"
	"encoding/json"
	"net/http"

	"golang.org/x/text/language"
)

const (
	flashValueCreated string = "text.created"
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
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)
	T := i18n.Func(langTag)
	metaPost := h.meta.MustPost(CollectionPath, langTag)
	escape := metaPost.Escape()

	var errsField errs.Fields
	allowedSources := sources{text, file}
	userData, filename, contents, errSource, proceed := parseMultipartFormOrRespond(w, r, langTag, escape, allowedSources)
	if !proceed {
		return
	}
	var err error
	var srcContents catalog.SourceContents
	if errSource != nil {
		errCoded, proceed := codedOrRespond(w, r, errSource, escape)
		if !proceed {
			return
		}
		errsField.AddCoded(sourceField, errCoded, T(i18n.TextsCreateFormUnselected))
	} else {
		if srcContents, err = catalog.ParseSourceContents(contents); err != nil {
			errCoded, proceed := codedOrRespond(w, r, err, escape)
			if !proceed {
				return
			}
			errsField = append(errsField, mapSourceContentsError(langTag, allowedSources, userData.Source, errCoded))
		}
	}

	var docName constraints.Label
	if docName, err = constraints.ParseLabel(userData.Name); err != nil {
		errCoded, proceed := codedOrRespond(w, r, err, escape)
		if !proceed {
			return
		}
		errsField = append(errsField, mapNameError(langTag, errCoded))
	}

	if len(errsField) > 0 {
		h.respondCreateErrors(w, r, userData, errsField, escape)
		return
	}

	doc, docID, err := h.service.CreateDocument(docName, deriveFilename(docName, filename, contents), srcContents)
	if err != nil {
		transport.InternalError(w, r, err, escape)
		return
	}

	metaItem := metaPost.ResourceGet().WithParams(itemParams(docID))
	itemPath := metaItem.Path()

	if transport.IsFullDocumentNavigation(r) {
		http.SetCookie(w, &http.Cookie{
			Name:   string(flashCreated),
			Value:  flashValueCreated,
			MaxAge: 60,
			Path:   itemPath.String(),
		})
		transport.SeeOther(w, r, itemPath, T(i18n.TextsCreateFlashSuccess))
		return
	}

	prefs := metaPost.Preferences(r.Header)
	if prefs.Has(meta.ReturnMinimal) {
		metaPost = metaPost.WithAppliedPreferences(meta.ReturnMinimal)
		transport.SetHeaders(w.Header(), metaPost.Headers())
		w.Header().Set("Location", itemPath.String())
		w.Header().Set("ETag", string(itemETagStrong(doc)))
		w.Header().Set("Link", itemLinksWithSearch(metaItem, langTag, docID, doc).String())
		transport.WriteNoBody(ctx, w, metaPost.SuccessStatus())
		return
	}

	responseType := transport.NegotiateOrFallback(r, metaItem.ResponseTypes())
	metaItem = metaItem.WithResponseType(responseType)
	metaPost = metaPost.WithResponseType(responseType)
	if prefs.Has(meta.ReturnRepresentation) {
		metaPost = metaPost.WithAppliedPreferences(meta.ReturnRepresentation)
	}

	var output []byte
	var etag string
	switch responseType {
	case mediatypes.HTML:
		output, err = h.bufferItemHTML(langTag, docID, doc, "", nil)
		if err == nil {
			etag = string(transport.GetEtagWeak(output))
		}
	case mediatypes.JSON:
		output, err = json.Marshal(newItemData(doc))
		etag = string(itemETagStrong(doc))
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		itemEscape := weblinking.New(weblinking.Up, itemPath.URL()).WithTitle(string(doc.Name))
		transport.InternalError(w, r, err, itemEscape)
		return
	}

	transport.SetHeaders(w.Header(), metaPost.Headers())
	w.Header().Set("Location", itemPath.String())
	w.Header().Set("Content-Location", itemPath.String())
	w.Header().Set("ETag", etag)
	w.Header().Set("Link", itemLinksWithSearch(metaItem, langTag, docID, doc).String())
	transport.Write(ctx, w, output, responseType, metaPost.SuccessStatus())
}

func (h *handler) respondCreateErrors(w http.ResponseWriter, r *http.Request, userData FormUserData, errsField errs.Fields, escape weblinking.Link) {
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)
	T := i18n.Func(langTag)
	responseType := transport.ResolveErrorContentType(r)

	var output []byte
	var err error
	switch responseType {
	case mediatypes.HTML:
		output, err = h.bufferCreateForm(langTag, newFormData(userData, &errsField, langTag))
	case mediatypes.ProblemJSON, mediatypes.JSON:
		output, err = transport.ProblemFieldError(ctx, errsField, "")
	case mediatypes.TextPlain:
		output = []byte(T(i18n.CommonErrorSummaryTitle) + "\n" + errsField.String())
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		transport.InternalError(w, r, err, escape)
		return
	}

	if responseType == mediatypes.ProblemJSON || responseType == mediatypes.JSON {
		w.Header().Set(
			"Link",
			weblinking.New(weblinking.DescribedBy, transport.ProblemErrorsPath.URL()).
				WithTitle(T(i18n.NavigationDocumentation)).
				String(),
		)
	}
	transport.SetErrorHeaders(w.Header())
	transport.Write(ctx, w, output, responseType, http.StatusUnprocessableEntity)
}
