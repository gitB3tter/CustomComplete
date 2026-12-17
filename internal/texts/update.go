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
	"io"
	"log/slog"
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
			textField: textSchema(langTag),
			fileField: fileSchema(langTag),
		}).
		WithNot(schema.Schema{Required: []string{textField, fileField}}).
		WithAdditionalProperties().
		WithTitle(T(i18n.NavigationDocsTextsEditForm))
}

func (h *handler) update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)
	T := i18n.Func(langTag)
	escapeParent := h.meta.Escape(ItemPathPattern, langTag)

	respondNotFound := func() {
		detail := T(i18n.TextsUpdateNotFound)
		transport.WriteError(
			w, r,
			http.StatusNotFound,
			transport.ProblemGeneric(detail),
			weblinking.Links{escapeParent},
			func(langTag language.Tag) ([]byte, error) {
				return ui.ErrorHTML(langTag, escapeParent, i18n.Translate(langTag, i18n.CommonErrorSummaryTitle), detail)
			},
		)
	}

	docID, err := catalog.ParseDocumentID(r.PathValue(string(textID)))
	if err != nil {
		respondNotFound()
		return
	}
	doc, err := h.service.GetDocument(docID)
	if err != nil {
		if errs.HasCode(err, errs.CodeNotFound) {
			respondNotFound()
		} else {
			transport.InternalError(w, r, err, escapeParent)
		}
		return
	}
	item := h.meta.Must(ItemPathPattern, langTag, itemParams(docID))
	itemEscape := item.Link(weblinking.About).WithTitle(string(doc.Name))

	userData, filenameRaw, contents, errSource, proceed := parseMultipartFormOrRespond(w, r, langTag, itemEscape, validSources)
	if !proceed {
		return
	}

	etagStrong := itemETagStrong(doc)
	if errPrecondition := conditional.ErrPrecondition(etagStrong, ifMatchValues(r)); errPrecondition != nil {
		status := preconditionStatus(errPrecondition)
		detail := updatePreconditionDetail(langTag, errPrecondition)
		transport.WriteError(
			w, r,
			status,
			transport.ProblemGeneric(detail),
			weblinking.Links{itemEscape},
			func(langTag language.Tag) ([]byte, error) {
				return h.bufferEditForm(
					langTag, docID, doc, userData,
					ui.Errors{editFormPreconditionError(langTag, itemEscape)},
					ui.Banner{},
					true,
				)
			},
		)
		return
	}

	respondInternalError := func(err error) {
		slog.ErrorContext(ctx, "update text failed", slog.Any("err", err))
		detail := T(i18n.TextsUpdateError)
		transport.WriteError(
			w, r,
			http.StatusInternalServerError,
			transport.ProblemGeneric(detail),
			weblinking.Links{escapeParent},
			func(langTag language.Tag) ([]byte, error) {
				return h.bufferEditForm(
					langTag, docID, doc, userData,
					nil,
					ui.Banner{Kind: ui.BannerError, Message: detail},
					false,
				)
			},
		)
	}

	var errsField errs.Fields
	var srcContents catalog.SourceContents
	if errSource != nil {
		errCoded, ok := errors.AsType[*errs.Coded](errSource)
		if !ok {
			respondInternalError(errSource)
			return
		}
		errsField.AddCoded(sourceField, *errCoded, T(i18n.TextsCreateFormUnselected))
	} else if userData.Source != keep {
		if srcContents, err = catalog.ParseSourceContents(contents); err != nil {
			errCoded, ok := errors.AsType[*errs.Coded](err)
			if !ok {
				respondInternalError(err)
				return
			}
			errsField = append(errsField, mapSourceContentsError(langTag, validSources, userData.Source, *errCoded))
		}
	}

	patchMeta := catalog.DocumentPatchMetadata{}

	var docName constraints.Label
	if docName, err = constraints.ParseLabel(userData.Name); err != nil {
		errCoded, ok := errors.AsType[*errs.Coded](err)
		if !ok {
			respondInternalError(err)
			return
		}
		errsField = append(errsField, mapNameError(langTag, *errCoded))
	} else {
		patchMeta.Name = &docName
	}

	if len(errsField) > 0 {
		transport.WriteError(
			w, r,
			http.StatusUnprocessableEntity,
			transport.ProblemFieldError(langTag, errsField, ""),
			weblinking.Links{itemEscape},
			func(langTag language.Tag) ([]byte, error) {
				return h.bufferEditForm(
					langTag, docID, doc, userData,
					newFormErrors(errsField, userData.Source, langTag),
					ui.Banner{},
					false,
				)
			},
		)
		return
	}

	var newDoc catalog.Document
	if userData.Source != keep {
		patchMeta.Filename = new(deriveFilename(docName, filenameRaw, contents))
		newDoc, err = h.service.UpdateDocument(docID, patchMeta, srcContents)
	} else {
		newDoc, err = h.service.PatchDocumentMetadata(docID, patchMeta)
	}
	if err != nil {
		if errs.HasCode(err, errs.CodeNotFound) {
			respondNotFound()
			return
		}
		respondInternalError(err)
		return
	}

	itemPath := item.Path()

	if transport.IsFullDocumentNavigation(r) {
		setFlash(w, itemPath, flashUpdated)
		transport.SeeOther(w, r, itemPath, item.ModifiedSuccess())
		return
	}

	prefs := item.PostPreferences(r.Header)
	if prefs.Has(meta.ReturnMinimal) {
		if mediatypes.ParseAccept(r.Header.Values("Accept")).ExplicitlyAccepts(mediatypes.HTML) {
			setFlash(w, itemPath, flashUpdated)
		}
		h.writeItemMinimal(w, r, item, item.PostHeaders(mediatypes.Type{}, httpath.Path{}, meta.ReturnMinimal), newDoc, http.StatusNoContent)
		return
	}

	responseType := transport.NegotiateOrFallback(r, item.ResponseTypes())
	var applied meta.Preferences
	if prefs.Has(meta.ReturnRepresentation) {
		applied = append(applied, meta.ReturnRepresentation)
	}
	h.writeItemRepresentation(w, r, item, item.PostHeaders(responseType, httpath.Path{}, applied...), docID, newDoc, responseType, item.PostSuccessStatus())
}

func (h *handler) patch(w http.ResponseWriter, r *http.Request) {
	langTag := i18n.LangTagFromContext(r.Context())
	escapeParent := h.meta.Escape(ItemPathPattern, langTag)

	docID, doc, proceed := h.getDocOrRespond(w, r, escapeParent)
	if !proceed {
		return
	}
	item := h.meta.Must(ItemPathPattern, langTag, itemParams(docID))
	itemEscape := item.Link(weblinking.About).WithTitle(string(doc.Name))

	etagStrong := itemETagStrong(doc)

	if errPrecondition := conditional.ErrPrecondition(etagStrong, r.Header.Values("If-Match")); errPrecondition != nil {
		status := preconditionStatus(errPrecondition)
		detail := updatePreconditionDetail(langTag, errPrecondition)
		transport.WriteError(
			w, r,
			status,
			transport.ProblemGeneric(detail),
			weblinking.Links{itemEscape},
			func(langTag language.Tag) ([]byte, error) {
				return ui.BadRequestHTML(langTag, itemEscape, detail)
			},
		)
		return
	}

	var mergePatch map[string]json.RawMessage
	body, err := io.ReadAll(r.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			transport.ContentTooLarge(w, r, i18n.FormatBytesLocale(h.meta.MustResource(ItemPathPattern).Patch.MaxContentSize, langTag), itemEscape)
		} else {
			transport.BadRequest(w, r, i18n.Translate(langTag, i18n.HTTPErrorBodyNotParseable), itemEscape)
		}
		return
	}
	if err = json.Unmarshal(body, &mergePatch); err != nil {
		transport.BadRequest(w, r, i18n.Translate(langTag, i18n.HTTPErrorBodyNotParseable), itemEscape)
		return
	}

	prefs := item.PatchPreferences(r.Header)
	var applied meta.Preferences
	handleLenient := prefs.Has(meta.HandlingLenient)
	if handleLenient {
		applied = append(applied, meta.HandlingLenient)
	} else if prefs.Has(meta.HandlingStrict) {
		applied = append(applied, meta.HandlingStrict)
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
		transport.WriteError(
			w, r,
			http.StatusUnprocessableEntity,
			transport.ProblemFieldError(langTag, errsField, ""),
			weblinking.Links{itemEscape},
			func(langTag language.Tag) ([]byte, error) {
				return ui.BadRequestHTML(langTag, itemEscape, errsField.String())
			},
		)
		return
	}

	newDoc := doc
	if !patch.Empty() {
		newDoc, err = h.service.PatchDocumentMetadata(docID, patch)
		if err != nil {
			if errs.HasCode(err, errs.CodeNotFound) {
				transport.NotFound(w, r, escapeParent)
				return
			}
			transport.InternalError(w, r, err, itemEscape)
			return
		}
	}

	if prefs.Has(meta.ReturnMinimal) {
		applied = append(applied, meta.ReturnMinimal)
		h.writeItemMinimal(w, r, item, item.PatchHeaders(mediatypes.Type{}, applied...), newDoc, http.StatusNoContent)
		return
	}

	responseType := transport.NegotiateOrFallback(r, item.ResponseTypes())
	if prefs.Has(meta.ReturnRepresentation) {
		applied = append(applied, meta.ReturnRepresentation)
	}
	h.writeItemRepresentation(w, r, item, item.PatchHeaders(responseType, applied...), docID, newDoc, responseType, http.StatusOK)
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
	escapeParent := h.meta.Escape(FilePathPattern, langTag)

	docID, doc, proceed := h.getDocOrRespond(w, r, escapeParent)
	if !proceed {
		return
	}
	file := h.meta.Must(FilePathPattern, langTag, itemParams(docID))
	itemEscape := file.Escape().WithTitle(string(doc.Name))

	etagFile := conditional.GetEtagStrongLiteral(string(doc.Hash))

	if errPrecondition := conditional.ErrPrecondition(etagFile, r.Header.Values("If-Match")); errPrecondition != nil {
		status := preconditionStatus(errPrecondition)
		detail := updatePreconditionDetail(langTag, errPrecondition)
		transport.WriteError(
			w, r,
			status,
			transport.ProblemGeneric(detail),
			weblinking.Links{itemEscape},
			func(langTag language.Tag) ([]byte, error) {
				return ui.BadRequestHTML(langTag, itemEscape, detail)
			},
		)
		return
	}

	contents, err := io.ReadAll(r.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			transport.ContentTooLarge(w, r, i18n.FormatBytesLocale(h.meta.MustResource(FilePathPattern).Get().MaxContentSize(), langTag), itemEscape)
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
		errsField := errs.Fields{mapFileError(langTag, errCoded)}
		transport.WriteError(
			w, r,
			http.StatusUnprocessableEntity,
			transport.ProblemFieldError(langTag, errsField, ""),
			weblinking.Links{itemEscape},
			func(langTag language.Tag) ([]byte, error) {
				return ui.BadRequestHTML(langTag, itemEscape, errsField.String())
			},
		)
		return
	}

	newDoc, err := h.service.UpdateDocument(docID, catalog.DocumentPatchMetadata{}, srcContents)
	if err != nil {
		if errs.HasCode(err, errs.CodeNotFound) {
			transport.NotFound(w, r, escapeParent)
			return
		}
		transport.InternalError(w, r, err, itemEscape)
		return
	}

	newETagFile := conditional.GetEtagStrongLiteral(string(newDoc.Hash))
	transport.SetHeaders(w.Header(), file.PutHeaders())
	w.Header().Set("ETag", conditional.ETag(newETagFile))
	w.Header().Set("Link", file.Links(mediatypes.Type{}, itemExpand(newDoc)).String())
	transport.WriteNoBody(w, http.StatusNoContent)
}

func (h *handler) writeItemMinimal(
	w http.ResponseWriter,
	r *http.Request,
	item meta.Instance,
	headers http.Header,
	doc catalog.Document,
	status int,
) {
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)
	transport.SetHeaders(w.Header(), headers)
	w.Header().Set("Link", itemLinksWithSearch(item, mediatypes.Type{}, langTag, doc).String())
	transport.WriteNoBody(w, status)
}

func (h *handler) writeItemRepresentation(
	w http.ResponseWriter,
	r *http.Request,
	item meta.Instance,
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
		output, err = h.bufferItemHTML(langTag, docID, doc, nil, ui.Banner{})
		if err == nil {
			etag = conditional.ETag(conditional.GetEtagWeak(output))
		}
	case mediatypes.JSON:
		output, err = json.Marshal(newItemData(doc))
		etag = conditional.ETag(itemETagStrong(doc))
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}
	if err != nil {
		itemEscape := item.Link(weblinking.About).WithTitle(string(doc.Name))
		respondRenderError(w, r, err, i18n.Translate(langTag, i18n.TextsUpdateRenderError), itemEscape)
		return
	}

	transport.SetHeaders(w.Header(), headers)
	w.Header().Set("ETag", etag)
	w.Header().Set("Link", itemLinksWithSearch(item, responseType, langTag, doc).String())
	transport.Write(ctx, w, output, responseType, status)
}

func updatePreconditionDetail(langTag language.Tag, errPrecondition error) string {
	if errors.Is(errPrecondition, conditional.ErrPreconditionFailed) {
		return i18n.Translate(langTag, i18n.TextsUpdatePreconditionFailed)
	}
	return i18n.Translate(langTag, i18n.TextsUpdatePreconditionRequired)
}
