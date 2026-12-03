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
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"golang.org/x/text/language"
)

var UpdateSchemaPath httpath.Path = schemaPath.Join("update")

func updateSchema(langTag language.Tag) schema.Root {
	T := i18n.Func(langTag)

	return schema.NewRoot(UpdateSchemaPath, map[string]schema.Schema{
		nameField: nameSchema(langTag),
	}).
		WithOptional(map[string]schema.Schema{
			sourceField: sourceSchema(langTag, validSources),
			textField:   textSchema(langTag),
			fileField:   fileSchema(langTag),
		}).
		WithAdditionalProperties().
		WithTitle(T(i18n.NavigationDocsTextsEditForm))
}

func (h *handler) update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)
	T := i18n.Func(langTag)
	metaPost := h.meta.MustPost(ItemPathPattern, langTag)
	escapeParent := metaPost.Escape()

	docID, doc, proceed := h.getDocOrRespond(w, r, escapeParent)
	if !proceed {
		return
	}
	metaPost = metaPost.WithParams(itemParams(docID))
	itemEscape := metaPost.Escape().WithTitle(string(doc.Name))

	userData, filenameRaw, contents, errSource, proceed := parseMultipartFormOrRespond(w, r, langTag, itemEscape, validSources)
	if !proceed {
		return
	}

	var err error
	var errsField errs.Fields
	var srcContents catalog.SourceContents
	if errSource != nil {
		errCoded, ok := codedOrRespond(w, r, errSource, itemEscape)
		if !ok {
			return
		}
		errsField.AddCoded(sourceField, errCoded, T(i18n.TextsCreateFormUnselected))
	} else if userData.Source != keep {
		if srcContents, err = catalog.ParseSourceContents(contents); err != nil {
			errCoded, ok := codedOrRespond(w, r, err, itemEscape)
			if !ok {
				return
			}
			errsField = append(errsField, mapSourceContentsError(langTag, validSources, userData.Source, errCoded))
		}
	}

	etagStrong := itemETagStrong(doc)

	respondError := func(err error) {
		h.respondUpdateErrors(w, r, docID, userData, doc, err, etagStrong, escapeParent, itemEscape)
	}

	if errPrecondition := transport.PreconditionHeaderOrForm(etagStrong, r, langTag); errPrecondition != nil {
		respondError(errPrecondition)
		return
	}
	patchMeta := catalog.DocumentPatchMetadata{}

	var docName constraints.Label
	if docName, err = constraints.ParseLabel(userData.Name); err != nil {
		errCoded, ok := codedOrRespond(w, r, err, itemEscape)
		if !ok {
			return
		}
		errsField = append(errsField, mapNameError(langTag, errCoded))
	} else {
		patchMeta.Name = &docName
	}

	if len(errsField) > 0 {
		respondError(&errsField)
		return
	}

	if userData.Source != keep {
		patchMeta.Filename = new(deriveFilename(docName, filenameRaw, contents))
		doc, err = h.service.UpdateDocument(docID, patchMeta, srcContents)
	} else {
		doc, err = h.service.PatchDocumentMetadata(docID, patchMeta)
	}
	if err != nil {
		respondError(err)
		return
	}

	metaItem := metaPost.ResourceGet()
	itemPath := metaItem.Path()
	flashCookie := &http.Cookie{
		Name:   string(flashUpdated),
		MaxAge: 60,
		Path:   itemPath.String(),
	}

	if transport.IsFullDocumentNavigation(r) {
		http.SetCookie(w, flashCookie)
		transport.SeeOther(w, r, itemPath, T(i18n.TextsUpdateFlashSuccess))
		return
	}

	prefs := metaPost.Preferences(r.Header)
	if prefs.Has(meta.ReturnMinimal) {
		if mediatypes.ParseAccept(r.Header.Values("Accept")).ExplicitlyAccepts(mediatypes.HTML) {
			http.SetCookie(w, flashCookie)
		}
		metaPost = metaPost.WithAppliedPreferences(meta.ReturnMinimal)
		h.writeItemMinimal(w, r, metaItem, metaPost.Headers(), docID, doc, http.StatusNoContent)
		return
	}

	responseType := transport.NegotiateOrFallback(r, metaItem.ResponseTypes())
	metaItem = metaItem.WithResponseType(responseType)
	metaPost = metaPost.WithResponseType(responseType)
	if prefs.Has(meta.ReturnRepresentation) {
		metaPost = metaPost.WithAppliedPreferences(meta.ReturnRepresentation)
	}
	h.writeItemRepresentation(w, r, metaItem, metaPost.Headers(), docID, doc, responseType, metaPost.SuccessStatus())
}

func (h *handler) patch(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	metaPatch := h.meta.MustPatch(ItemPathPattern, langTag)
	escapeParent := metaPatch.Escape()

	docID, doc, proceed := h.getDocOrRespond(w, r, escapeParent)
	if !proceed {
		return
	}
	metaPatch = metaPatch.WithParams(itemParams(docID))
	itemEscape := metaPatch.Escape().WithTitle(string(doc.Name))

	etagStrong := itemETagStrong(doc)

	if errPrecondition := transport.Precondition(etagStrong, r.Header.Get("If-Match"), langTag); errPrecondition != nil {
		h.respondUpdateErrors(w, r, docID, FormUserData{}, doc, errPrecondition, etagStrong, escapeParent, itemEscape)
		return
	}

	var mergePatch map[string]json.RawMessage
	body, err := io.ReadAll(r.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			transport.ContentTooLarge(w, r, i18n.FormatBytesLocale(h.meta.MustPath(ItemPathPattern).Patch.MaxContentSize, langTag), itemEscape)
		} else {
			transport.BadRequest(w, r, i18n.Translate(langTag, i18n.HTTPErrorBodyNotParseable), itemEscape)
		}
		return
	}
	if err = json.Unmarshal(body, &mergePatch); err != nil {
		transport.BadRequest(w, r, i18n.Translate(langTag, i18n.HTTPErrorBodyNotParseable), itemEscape)
		return
	}

	prefs := metaPatch.Preferences(r.Header)
	handleLenient := prefs.Has(meta.HandlingLenient)
	if handleLenient {
		metaPatch = metaPatch.WithAppliedPreferences(meta.HandlingLenient)
	} else if prefs.Has(meta.HandlingStrict) {
		metaPatch = metaPatch.WithAppliedPreferences(meta.HandlingStrict)
	}

	writeRaw, errsField, err := parseMergePatchFields(mergePatch, doc, handleLenient, langTag)
	if err != nil {
		transport.BadRequest(w, r, i18n.Translate(langTag, i18n.HTTPErrorBodyNotParseable), itemEscape)
		return
	}

	patch := catalog.DocumentPatchMetadata{}

	if rawFilename, ok := writeRaw[filenameField]; ok {
		var filename constraints.SafeFilename
		if handleLenient {
			filename, err = constraints.CanonicalSafeFilename(rawFilename)
		} else {
			filename, err = constraints.ParseSafeFilename(rawFilename)
		}
		if err != nil {
			errCoded, ok := codedOrRespond(w, r, err, itemEscape)
			if !ok {
				return
			}
			errsField = append(errsField, mapFilenameError(langTag, errCoded))
		} else {
			patch.Filename = new(filename)
		}
	}

	rawName, ok := writeRaw[nameField]
	if ok {
		docName, err := constraints.ParseLabel(rawName)
		if err != nil {
			errCoded, ok := codedOrRespond(w, r, err, itemEscape)
			if !ok {
				return
			}
			errsField = append(errsField, mapNameError(langTag, errCoded))
		} else {
			patch.Name = new(docName)
		}
	}

	if len(errsField) > 0 {
		h.respondUpdateErrors(w, r, docID, FormUserData{Name: rawName}, doc, &errsField, etagStrong, escapeParent, itemEscape)
		return
	}

	newDoc := doc
	if !patch.Empty() {
		newDoc, err = h.service.PatchDocumentMetadata(docID, patch)
		if err != nil {
			userData := FormUserData{}
			if patch.Name != nil {
				userData.Name = string(*patch.Name)
			}
			h.respondUpdateErrors(w, r, docID, userData, doc, err, etagStrong, escapeParent, itemEscape)
			return
		}
	}

	metaItem := metaPatch.ResourceGet()
	if prefs.Has(meta.ReturnMinimal) {
		metaPatch = metaPatch.WithAppliedPreferences(meta.ReturnMinimal)
		h.writeItemMinimal(w, r, metaItem, metaPatch.Headers(), docID, newDoc, http.StatusNoContent)
		return
	}

	responseType := transport.NegotiateOrFallback(r, metaItem.ResponseTypes())
	metaItem = metaItem.WithResponseType(responseType)
	metaPatch = metaPatch.WithResponseType(responseType)
	if prefs.Has(meta.ReturnRepresentation) {
		metaPatch = metaPatch.WithAppliedPreferences(meta.ReturnRepresentation)
	}
	h.writeItemRepresentation(w, r, metaItem, metaPatch.Headers(), docID, newDoc, responseType, http.StatusOK)
}

func parseMergePatchFields(
	mergePatch map[string]json.RawMessage,
	doc catalog.Document,
	handleLenient bool,
	langTag language.Tag,
) (writeRaw map[string]string, errsField errs.Fields, err error) {
	T := i18n.Func(langTag)
	//writeable field -> type-error message
	write := map[string]string{nameField: T(i18n.TextsFieldNameType), filenameField: T(i18n.TextsFieldFilenameType)}
	writeRaw = make(map[string]string, len(write))
	//readonly field -> error message
	readOnly := map[string]string{"filesize": T(i18n.TextsFieldFilesizeReadOnly), "filehash": T(i18n.TextsFieldFilehashReadOnly)}
	for key, raw := range mergePatch {
		if message, ok := write[key]; ok {
			switch actual := schema.JsonType(raw); actual {
			case schema.String:
				var str string
				if err = json.Unmarshal(raw, &str); err != nil {
					return nil, nil, err
				}
				writeRaw[key] = str
			case schema.Null:
				if key == nameField {
					message = T(i18n.TextsFieldNameRequired)
				} else {
					message = T(i18n.TextsFieldFileNameRequired)
				}
				errsField.AddCoded(key, errs.Required(), message)
			default:
				errsField.AddCoded(key, errs.Type(schema.String, actual), message)
			}
			continue
		}
		if message, ok := readOnly[key]; ok {
			switch key {
			case "filesize":
				errsField = appendReadOnly(handleLenient, errsField, raw, doc.Filesize, key, message)
			case "filehash":
				errsField = appendReadOnly(handleLenient, errsField, raw, doc.Hash, key, message)
			}
			continue
		}
		if !handleLenient {
			errsField.AddCoded(key, errs.AdditionalProperties(), T(i18n.CommonErrorAdditionalProperties, key))
		}
	}
	return writeRaw, errsField, nil
}

func appendReadOnly[T comparable](handleLenient bool, errsField errs.Fields, raw json.RawMessage, currentVal T, name string, message string) errs.Fields {
	if handleLenient {
		var clientVal T
		if err := json.Unmarshal(raw, &clientVal); err != nil || clientVal != currentVal {
			errsField.AddCoded(name, errs.ReadOnly(), message)
		}
	} else {
		errsField.AddCoded(name, errs.ReadOnly(), message)
	}
	return errsField
}

func (h *handler) replaceFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)
	T := i18n.Func(langTag)
	metaPut := h.meta.MustPut(FilePathPattern, langTag)
	escapeParent := metaPut.Escape()

	docID, doc, proceed := h.getDocOrRespond(w, r, escapeParent)
	if !proceed {
		return
	}
	metaPut = metaPut.WithParams(itemParams(docID))
	itemEscape := metaPut.Escape().WithTitle(string(doc.Name))

	etagFile := transport.GetEtagStrongLiteral(string(doc.Hash))

	if errPrecondition := transport.Precondition(etagFile, r.Header.Get("If-Match"), langTag); errPrecondition != nil {
		h.respondReplaceFileErrors(w, r, errPrecondition, etagFile, escapeParent, itemEscape)
		return
	}

	contents, err := io.ReadAll(r.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			transport.ContentTooLarge(w, r, i18n.FormatBytesLocale(h.meta.MustPath(FilePathPattern).Put.MaxContentSize, langTag), itemEscape)
		} else {
			transport.BadRequest(w, r, T(i18n.HTTPErrorBodyNotParseable), itemEscape)
		}
		return
	}
	srcContents, err := catalog.ParseSourceContents(contents)
	if err != nil {
		errCoded, ok := codedOrRespond(w, r, err, itemEscape)
		if !ok {
			return
		}
		h.respondReplaceFileErrors(w, r, &errs.Fields{mapFileError(langTag, errCoded)}, etagFile, escapeParent, itemEscape)
		return
	}

	newDoc, err := h.service.UpdateDocument(docID, catalog.DocumentPatchMetadata{}, srcContents)
	if err != nil {
		h.respondReplaceFileErrors(w, r, err, etagFile, escapeParent, itemEscape)
		return
	}

	newETagFile := transport.GetEtagStrongLiteral(string(newDoc.Hash))
	transport.SetHeaders(w.Header(), metaPut.Headers())
	w.Header().Set("ETag", string(newETagFile))
	w.Header().Set("Link", metaPut.Links(map[httpath.Pattern][]meta.LinkExpand{
		ItemPathPattern: {{Title: string(newDoc.Name)}},
	}).String())
	transport.WriteNoBody(ctx, w, http.StatusNoContent)
}

func (h *handler) writeItemMinimal(
	w http.ResponseWriter,
	r *http.Request,
	metaItem meta.RequestGet,
	headers http.Header,
	docID catalog.DocumentID,
	doc catalog.Document,
	status int,
) {
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)
	transport.SetHeaders(w.Header(), headers)
	w.Header().Set("ETag", string(itemETagStrong(doc)))
	w.Header().Set("Link", itemLinksWithSearch(metaItem, langTag, docID, doc).String())
	transport.WriteNoBody(ctx, w, status)
}

func (h *handler) writeItemRepresentation(
	w http.ResponseWriter,
	r *http.Request,
	metaItem meta.RequestGet,
	headers http.Header,
	docID catalog.DocumentID,
	doc catalog.Document,
	responseType mediatypes.Type,
	status int,
) {
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)

	var output []byte
	var etag string
	var err error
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
		itemEscape := weblinking.New(weblinking.Up, metaItem.Path().URL()).WithTitle(string(doc.Name))
		transport.InternalError(w, r, err, itemEscape)
		return
	}

	transport.SetHeaders(w.Header(), headers)
	w.Header().Set("ETag", etag)
	w.Header().Set("Link", itemLinksWithSearch(metaItem, langTag, docID, doc).String())
	transport.Write(ctx, w, output, responseType, status)
}

func (h *handler) respondUpdateErrors(
	w http.ResponseWriter,
	r *http.Request,
	docID catalog.DocumentID,
	userData FormUserData,
	doc catalog.Document,
	err error,
	etagStrong transport.ETagStrong,
	escapeParent weblinking.Link,
	itemEscape weblinking.Link,
) {
	respondItemError(w, r, err, etagStrong, escapeParent, itemEscape, func(langTag language.Tag) ([]byte, error) {
		return h.bufferEditForm(langTag, docID, doc.Name, newEditFormData(userData, doc, err, etagStrong, langTag))
	})
}

func (h *handler) respondReplaceFileErrors(
	w http.ResponseWriter,
	r *http.Request,
	err error,
	etagFile transport.ETagStrong,
	escapeParent weblinking.Link,
	itemEscape weblinking.Link,
) {
	respondItemError(w, r, err, etagFile, escapeParent, itemEscape, func(langTag language.Tag) ([]byte, error) {
		return ui.BadRequestHTML(langTag, itemEscape, formatUpdateErrorText(langTag, err))
	})
}

func formatUpdateErrorText(langTag language.Tag, err error) string {
	if errsField, ok := errors.AsType[*errs.Fields](err); ok {
		return i18n.Translate(langTag, i18n.CommonErrorSummaryTitle) + "\n" + errsField.String()
	}
	return err.Error()
}

func respondItemError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
	etagStrong transport.ETagStrong,
	escapeParent weblinking.Link,
	itemEscape weblinking.Link,
	htmlFn func(language.Tag) ([]byte, error),
) {
	var status int
	if errPre, ok := errors.AsType[*transport.ErrorPrecondition](err); ok {
		status = errPre.Status()
	} else if _, ok := errors.AsType[*errs.Fields](err); ok {
		status = http.StatusUnprocessableEntity
	} else if errs.HasCode(err, errs.CodeNotFound) {
		transport.NotFound(w, r, escapeParent)
		return
	} else {
		transport.InternalError(w, r, err, itemEscape)
		return
	}

	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)
	T := i18n.Func(langTag)
	responseType := transport.ResolveErrorContentType(r)

	var (
		output    []byte
		etag      string
		link      string
		renderErr error
	)
	switch responseType {
	case mediatypes.HTML:
		output, renderErr = htmlFn(langTag)
		if renderErr == nil {
			etag = string(transport.GetEtagWeak(output))
			link = itemEscape.String()
		}
	case mediatypes.ProblemJSON, mediatypes.JSON:
		if errPre, ok := errors.AsType[*transport.ErrorPrecondition](err); ok {
			output, renderErr = transport.ProblemGeneric(errPre.Error())
			link = itemEscape.String()
		} else if errsField, ok := errors.AsType[*errs.Fields](err); ok {
			output, renderErr = transport.ProblemFieldError(ctx, *errsField, "")
			link = weblinking.New(weblinking.DescribedBy, transport.ProblemErrorsPath.URL()).
				WithTitle(T(i18n.NavigationDocumentation)).
				String()
		}
		etag = string(etagStrong)
	case mediatypes.TextPlain:
		output = []byte(formatUpdateErrorText(langTag, err))
		etag = string(etagStrong)
		link = itemEscape.String()
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if renderErr != nil {
		transport.InternalError(w, r, renderErr, itemEscape)
		return
	}

	transport.SetErrorHeaders(w.Header())
	w.Header().Set("ETag", etag)
	w.Header().Set("Link", link)
	transport.Write(ctx, w, output, responseType, status)
}
