package texts

import (
	"customcomplete/internal/catalog"
	"customcomplete/internal/constraints"
	"customcomplete/internal/errs"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"customcomplete/internal/transport"
	"customcomplete/internal/weblinking"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

const (
	//advisory limit, recommend file upload instead if over
	textMaxWords     int   = 100000
	networkBufferMB  int64 = 5                                           // Other Fields + Protocol Overhead + small output
	maxPayloadSizeMB int64 = constraints.MaxFileSizeMB + networkBufferMB // Network Limit
	maxPayloadSize   int64 = maxPayloadSizeMB * 1_000_000
)

var (
	schemaPath httpath.Path      = routes.DocsSchemasPath.Join("texts")
	textID     httpath.PathParam = httpath.MustPathParam("textID")
)

type formFieldErrors map[string]string

func newFormFieldErrors(err error, src source, langTag language.Tag) (errsFormField formFieldErrors) {

	errsFormField = make(formFieldErrors)

	errsField, ok := errors.AsType[*errs.Fields](err)
	if !ok {
		return
	}
	// if no known source selected => show only error to select a source, dont show errors of (non-visible until checked) text or file
	sourceSelected := slices.Contains(validSources, src)

	for _, errField := range *errsField {
		//if there are multiple, only put one error
		if _, ok := errsFormField[errField.Name]; !ok {
			if !sourceSelected && slices.Contains(validSources, source(errField.Name)) {
				errsFormField[sourceField] = i18n.Translate(langTag, i18n.TextsCreateFormUnselected)
				continue
			}
			errsFormField[errField.Name] = errField.Reason
		}
	}
	return
}

type FormUserData struct {
	Name   string
	Source source
	Text   string
}

type formData struct {
	FormUserData
	//Errors
	Errors formFieldErrors
	//constraints
	NameMaxCodePoints int
	WordMax           int
	WordMaxFmt        string
	WordMin           int64
	FilesizeLimit     int64
	FilesizeLimitMB   int64
}

func newFormData(userData FormUserData, err error, langTag language.Tag) formData {
	return formData{
		FormUserData:      userData,
		Errors:            newFormFieldErrors(err, userData.Source, langTag),
		NameMaxCodePoints: catalog.DocumentNameMaxCodePoints,
		WordMax:           textMaxWords,
		WordMaxFmt:        message.NewPrinter(langTag).Sprintf("%d", textMaxWords),
		WordMin:           catalog.MinWordsContents,
		FilesizeLimit:     constraints.MaxFileSize,
		FilesizeLimitMB:   constraints.MaxFileSizeMB,
	}
}

func parseMultipartFormOrRespond(w http.ResponseWriter, r *http.Request, langTag language.Tag, escape weblinking.Link, allowedSources sources) (userData FormUserData, filename string, contents []byte, errSource error, proceed bool) {
	err := r.ParseMultipartForm(maxPayloadSize)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			transport.ContentTooLarge(w, r, i18n.FormatBytesLocale(maxPayloadSize, langTag), escape)
		} else {
			transport.BadRequest(w, r, i18n.Translate(langTag, i18n.HTTPErrorBodyNotParseable), escape)
		}
		proceed = false
		return
	}
	defer r.MultipartForm.RemoveAll()

	userData.Name = r.PostFormValue(nameField)
	if slices.Contains(validSources, source(r.PostFormValue(sourceField))) {
		userData.Source = source(r.PostFormValue(sourceField))
	}
	userData.Text = r.PostFormValue(textField)

	switch userData.Source {
	case text:
		contents = []byte(userData.Text)
	case "", file:
		multipartFile, header, err := r.FormFile(fileField)
		if err != nil && !errors.Is(err, http.ErrMissingFile) {
			transport.InternalError(w, r, err, escape)
			return FormUserData{}, "", []byte{}, nil, false
		} else if err == nil {
			defer multipartFile.Close()
			if userData.Source == "" && len(userData.Text) > 0 {
				errSource = new(errs.Enum(allowedSources.toAny(), r.PostFormValue(sourceField)))
				proceed = true
				return
			}
			userData.Source = file
			limitedFile := io.LimitReader(multipartFile, constraints.MaxFileSize+1)
			contents, err = io.ReadAll(limitedFile)
			if err != nil {
				transport.InternalError(w, r, err, escape)
				return FormUserData{}, "", []byte{}, nil, false
			}
			filename = header.Filename

		} else if userData.Source == "" && len(userData.Text) > 0 {
			userData.Source = text
			contents = []byte(userData.Text)
		}
	}

	return userData, filename, contents, nil, true
}

func (h *handler) getDocOrRespond(w http.ResponseWriter, r *http.Request, escape weblinking.Link) (docID catalog.DocumentID, doc catalog.Document, proceed bool) {
	var err error
	if docID, err = catalog.ParseDocumentID(r.PathValue(string(textID))); err != nil {
		transport.NotFound(w, r, escape)
		return
	}

	if doc, err = h.service.GetDocument(docID); err != nil {
		if errs.HasCode(err, errs.CodeNotFound) {
			transport.NotFound(w, r, escape)
		} else {
			transport.InternalError(w, r, err, escape)
		}
	}
	proceed = err == nil
	return
}

func codedOrRespond(w http.ResponseWriter, r *http.Request, err error, escape weblinking.Link) (errs.Coded, bool) {
	errCoded, ok := errors.AsType[*errs.Coded](err)
	if !ok {
		transport.InternalError(w, r, err, escape)
		return errs.Coded{}, false
	}
	return *errCoded, true
}

// fields
// name of the field for choosing to provide text(-area content) or file(-input upload)
const sourceField = "source"

type source string

const (
	keep source = "keep"
	text source = source(textField)
	file source = source(fileField)
)

type sources []source

var validSources = sources{
	keep,
	text,
	file,
}

func (srcs sources) toAny() (out []any) {
	out = make([]any, 0, len(srcs))
	for _, src := range srcs {
		out = append(out, src)
	}
	return
}

func sourceSchema(langTag language.Tag, validSources sources) schema.Schema {
	return schema.New(schema.String).
		WithEnum(validSources.toAny()...).
		WithMeta(
			i18n.Translate(langTag, i18n.TextsEditFormChoice),
			i18n.Translate(langTag, i18n.TextsEditFormChoice),
		)
}

// name of field naming the resource
const nameField = "name"

func nameSchema(langTag language.Tag) schema.Schema {
	return new(constraints.Label).Schema().
		WithMeta(
			i18n.Translate(langTag, i18n.TextsFieldName),
			i18n.Translate(langTag, i18n.TextsFieldNameHint, catalog.DocumentNameMaxCodePoints),
		)
}

func mapNameError(langTag language.Tag, errCoded errs.Coded) errs.Field {
	T := i18n.Func(langTag)
	var reason string
	switch errCoded.Code() {
	case errs.CodeMaxCodePoints:
		reason = T(i18n.TextsFieldNameMaxCodePoints, errs.ParamOr(errCoded, errs.Limit, catalog.DocumentNameMaxCodePoints))
	case errs.CodeRequired:
		reason = T(i18n.TextsFieldNameRequired)
	default:
		reason = T(i18n.CommonErrorUnknown)
	}
	return errs.FieldFromCoded(nameField, errCoded, reason)
}

// name of field containing text (and value for "source" to choose text(-area content))
const textField = "text"

func textSchema(langTag language.Tag) schema.Schema {
	return new(catalog.SourceContents).Schema().
		WithMeta(
			i18n.Translate(langTag, i18n.TextsFieldText),
			i18n.Translate(langTag, i18n.TextsFieldTextHint, message.NewPrinter(langTag).Sprintf("%d", textMaxWords)),
		)
}

// name of the field containing a file upload (and value for "source" to choose file(-input upload))
const fileField = "file"

func fileSchema(langTag language.Tag) schema.Schema {
	return new(catalog.SourceContents).Schema().
		WithContentMediaType(mediatypes.TextPlain).
		WithMeta(
			i18n.Translate(langTag, i18n.TextsFieldFile),
			i18n.Translate(langTag, i18n.TextsFieldFileHint, constraints.MaxFileSizeMB),
		)
}

func mapFileError(langTag language.Tag, errCoded errs.Coded) errs.Field {
	return mapContentsError(langTag, fileField, errCoded, i18n.TextsFieldFileMissing, i18n.TextsFieldFileMinWords, i18n.TextsFieldFileMaxBytes, i18n.TextsFieldFileInvalidUTF8)
}

func mapSourceContentsError(langTag language.Tag, allowed sources, actual source, errCoded errs.Coded) errs.Field {
	switch actual {
	case file:
		return mapFileError(langTag, errCoded)
	case text:
		return mapContentsError(langTag, textField, errCoded, i18n.TextsFieldTextMissing, i18n.TextsFieldTextMinWords, i18n.TextsFieldTextMaxBytes, i18n.TextsFieldTextInvalidUTF8)
	default:
		return errs.FieldFromCoded(sourceField, errs.Enum(allowed.toAny(), actual), i18n.Translate(langTag, i18n.TextsCreateFormUnselected))
	}
}

func mapContentsError(langTag language.Tag, field string, errCoded errs.Coded, required, minWords, maxBytes, invalid i18n.Key) errs.Field {
	T := i18n.Func(langTag)
	var reason string
	switch errCoded.Code() {
	case errs.CodeRequired:
		reason = T(required)
	case errs.CodeMinWords:
		reason = T(minWords, errs.ParamOr(errCoded, errs.Limit, catalog.MinWordsContents))
	case errs.CodeMaxBytes:
		reason = T(
			maxBytes,
			errs.ParamOr(errCoded, errs.Limit, constraints.MaxFileSize)/1_000_000,
		)
	case errs.CodeInvalid:
		if errCoded.Params()[errs.Encoding] == "utf-8" {
			reason = T(invalid)
		} else {
			reason = T(i18n.CommonErrorUnknown)
		}
	default:
		reason = T(i18n.CommonErrorUnknown)
	}
	return errs.FieldFromCoded(field, errCoded, reason)
}

// For edit-/create-form derived, explicitly settable via PATCH
const filenameField = "filename"

func mapFilenameError(langTag language.Tag, errCoded errs.Coded) errs.Field {
	T := i18n.Func(langTag)
	var reason string
	switch errCoded.Code() {
	case errs.CodeMinCodePoints:
		reason = T(i18n.TextsFieldFilenameMinCodePoints, errs.ParamOr(errCoded, errs.Limit, constraints.SafeFileNameMinCodePoints))
	case errs.CodeMaxBytes:
		reason = T(i18n.TextsFieldFilenameMaxBytes, errs.ParamOr(errCoded, errs.Limit, constraints.SafeFileNameMaxBytes))
	case errs.CodePattern:
		reason = T(i18n.TextsFieldFilenamePattern)
	case errs.CodeInvalid:
		p := errCoded.Params()
		if p[errs.Encoding] == "utf-8" {
			reason = T(i18n.TextsFieldFileInvalidUTF8)
		} else {
			reason = T(i18n.CommonErrorUnknown)
		}
	default:
		reason = T(i18n.CommonErrorUnknown)
	}
	return errs.FieldFromCoded(filenameField, errCoded, reason)
}

func deriveFilename(docName constraints.Label, fileheaderName string, contents []byte) constraints.SafeFilename {
	return constraints.DeriveSafeFilename(
		string(docName),
		strings.TrimSuffix(fileheaderName, ".txt"),
		constraints.FirstBytes(string(contents[:min(50, len(contents))]), 50),
	)
}
