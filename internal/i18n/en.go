package i18n

var translationsEn = map[Key]string{
	//App-wide
	ApplicationName: "CustomComplete",

	//---
	//Shared
	//eg. for (POST) fetch throwing, unsure if succeeded
	CommonErrorService:              "There is a problem with the service",
	CommonAnchorNewTab:              "(opens in a new tab)",
	CommonActionCancel:              "Cancel",
	CommonActionEdit:                "Edit",
	CommonActionDelete:              "Delete",
	CommonActionSaveChanges:         "Save changes",
	CommonActionChooseLanguage:      "Choose Language",
	CommonActionChooseReturn:        "Choose response format",
	CommonActionChooseReturnApplied: "format choice applied",
	CommonYes:                       "Yes",
	CommonNo:                        "No",

	//Warnings and Notification
	CommonNotificationInfo:          "Important",
	CommonNotificationSuccess:       "Success",
	CommonNotificationWarning:       "Warning",
	CommonWarningNoUndo:             "You cannot undo this action",
	CommonErrorSummaryTitle:         "There is a problem",
	CommonErrorMessagePrefixSR:      "Error",
	CommonErrorUnknown:              "An unknown error occured",
	CommonErrorAdditionalProperties: "unknown field %s",

	// counting words
	CommonCountWordsInfo:           "You can enter up to %s words",
	CommonCountWordsRemainingOne:   "You have 1 word remaining",
	CommonCountWordsRemainingOther: "You have %d words remaining",
	CommonCountWordsToomanyOne:     "You have 1 word too many",
	CommonCountWordsToomanyOther:   "You have %d words too many",
	CommonCountWordsOne:            "1 word",
	CommonCountWordsOther:          "%s words",
	//attachment
	CommonNoteThisPage:            "(this page)",
	CommonTypeLabelPlainText:      "Plain Text",
	CommonTypeLabelMultipartForm:  "Multipart form data",
	CommonTypeLabelURLEncodedForm: "URL-encoded form",
	CommonActionDownload:          "Download",

	//---
	//Navigation
	//General
	NavigationSkipToMainContent:   "Skip to main content",
	NavigationBreadcrumb:          "Breadcrumbs",
	NavigationBack:                "Back",
	NavigationHome:                "Home",
	NavigationTextsCollection:     "Texts",
	NavigationTextsCreateForm:     "Add Text",
	TextsStatusTitle:              "Status of \"%s\"",
	TextsEditFormTitle:            `Edit "%s"`,
	NavigationSuggestions:         "Suggestions",
	NavigationDocumentation:       "Documentation",
	NavigationDocsSchemas:         "Schema",
	NavigationDocsProblemsGeneric: "Generic",
	NavigationDocsProblemsErrors:  "Errors",
	NavigationDocsProblemsError:   "Error",
	NavigationDocsRels:            "Extension Link Relations",
	NavigationDocsDeleteForm:      "delete-form",
	NavigationDocsSpecs:           "OpenAPI Specification",
	NavigationTextsItem:           "Text",
	NavigationTextsStatus:         "Status",
	NavigationDocsTextsEditForm:   "Edit Text",
	NavigationDocsTextsDeleteForm: "Delete Text",

	//---
	//HTTP
	//303
	HTTPRedirectSeeOther:        "You are being redirected",
	HTTPRedirectMetaDescription: "You are being redirected to another page",
	HTTPRedirectAnchorLabel:     "Continue to the next page",

	//OpenAPI descriptions
	HTTPNotModified:          "This resource has not changed",
	HTTPNoContentEventStream: "No further events (event stream ended)",
	HTTPETag:                 "Entity tag of the representation",
	HTTPETagStrong:           "Strong entity tag",
	HTTPETagStrongFor:        "Entity tag (strong for %s)",
	HTTPLink:                 "Related resources and alternate representations",

	//Errors
	//400
	HTTPErrorRequestBodyNotAllowed: "This request must not include a body",
	HTTPErrorBodyNotParseable:      "The request contents can not be read",
	//404
	HTTPErrorNotFound:            "Page not found",
	HTTPErrorNotFoundDescription: "If you typed the web address, check it is correct. If you pasted the web address, check you copied the entire address.",
	//406
	HTTPErrorNotAcceptable:            "Requested format not available",
	HTTPErrorNotAcceptableDescription: "This page is not available in any of the formats you asked for.",
	HTTPErrorNotAcceptableAvailable:   "Available formats are: %s",
	//412
	HTTPErrorPreconditionFailedDescription: "Your changes have not been saved. The current ETag and given ETag do not match",
	//413
	HTTPErrorContentTooLargeDescription: "Reduce the amount of data you send and try again.",
	HTTPErrorContentTooLargeMaxSize:     "Max Request size is %s",
	//415
	HTTPErrorUnsupportedMediaType:            "Content type not supported",
	HTTPErrorUnsupportedMediaTypeDescription: "The request uses the content type %s. These content types are supported: %s",
	//requires sent mediatypes.Type.String() and processable mediatypes.Types, contains HTML
	HTTPErrorUnsupportedMediaTypeMetaDescription: "The requested content type is not supported",
	//428
	HTTPErrorPreconditionRequiredDescription: "Your changes have not been saved. The request must be conditional using If-Match with the current ETag",
	//500
	HTTPErrorInternalServerErrorMetaDescription: "The server could not complete your request",
	HTTPErrorInternalServerErrorTryAgain:        "Try again later",

	//---
	//Texts
	//Fields
	//Name
	TextsFieldName:              "Name",
	TextsFieldNameHint:          "For example Hamlet. Must be %d characters or fewer",
	TextsFieldNameRequired:      "Enter a name",
	TextsFieldNameMaxCodePoints: "Name must be %d characters or fewer",
	//File
	TextsFieldFile:                    "File",
	TextsFieldFileHint:                "Must be a .txt file, %d MB or smaller",
	TextsFieldFileMissing:             "Select a file",
	TextsFieldFileMinWords:            "The selected file must contain at least %d words",
	TextsFieldFileMaxBytes:            "The selected file must be %d MB or smaller",
	TextsFieldFileInvalidUTF8:         "The selected file must be a UTF-8 plain text file",
	TextsFieldFileInvalidTXT:          "The selected file must be a text file (.txt)",
	TextsFieldFileInvalidNotParseable: "The selected file could not be read. Try choosing the file again",
	//Text
	TextsFieldText:            "Text",
	TextsFieldTextHint:        "Type or paste your text here. For texts with more than %s words uploading a file is recommended",
	TextsFieldTextHintMB:      "Maximum size is %d MB",
	TextsFieldTextMissing:     "Enter text",
	TextsFieldTextMinWords:    "Text must be at least %d words",
	TextsFieldTextMaxBytes:    "Text must be %d MB or smaller",
	TextsFieldTextInvalidUTF8: "Text must be valid UTF-8",
	TextsFieldTextInfo:        "Pasted text and uploaded files can be up to %d MB",
	TextsFieldTextWordsOver:   "file upload recommended",

	//source

	//API field validation
	TextsFieldNameType:              "Name must be a string",
	TextsFieldNameInvalidUTF8:       "Name contains invalid UTF-8 characters",
	TextsFieldFileNameRequired:      "Enter a filename",
	TextsFieldFilenameMinCodePoints: "Filename must be at least %d characters",
	TextsFieldFilenameMaxBytes:      "Filename must be %d bytes or fewer",
	TextsFieldFilenamePattern:       "Filename may only contain lowercase letters, numbers, and single hyphens",
	TextsFieldFilenameInvalid:       "Filename is invalid",
	TextsFieldFilenameType:          "Filename must be a string",
	TextsFieldFilenameInvalidUTF8:   "Filename contains invalid UTF-8 characters",
	TextsFieldFilesizeReadOnly:      "Filesize is derived from the text and cannot be changed directly",
	TextsFieldFilehashReadOnly:      "Filehash is derived from the text and cannot be changed directly",

	//collection
	TextsCollectionMetaDescription: "Upload and manage text files for autocomplete and next word suggestions",
	TextsCollectionActionLabel:     "Add a text",

	//create-form
	TextsCreateFormMetaDescription: "Upload a text file to use for autocomplete and next word suggestions",
	TextsCreateFormUnselected:      "Choose an option",
	TextsCreateFormActionLabel:     "Add text",
	TextsCreateFormError:           "Your text may not have been created. Try again, or",
	TextsCreateFormErrorLabelLink:  "check your texts",
	TextsCreateFormChoice:          "How do you want to provide the text?",
	TextsCreateFormChoiceText:      "Type or paste text",
	TextsCreateFormChoiceFile:      "Upload a file",

	//create
	TextsCreateFlashSuccess: "The text has been created",
	TextsCreateError:        "Your text was not created. Try again.",
	TextsCreateRenderError:  "Your text was created, but the page could not be displayed.",

	//item
	TextsItemDescription:         "Text used for autocomplete and next word suggestions",
	TextsItemMetaDescription:     "%s. Text used for autocomplete and next word suggestions.",
	TextsItemDialogDeleteKeep:    "Keep text",
	TextsItemSeeStatus:           "View Status",
	TextsItemGetSuggestions:      "Get Suggestions",
	TextsItemRefreshForWordcount: "Refresh page for word count",
	TextsItemManage:              "Manage",

	//file
	TextsFileDescription: "Raw plain-text contents of a text",

	//status
	TextsStatusDescription:     "Processing status of a text",
	TextsStatusMetaDescription: `Processing status of text "%s"`,
	TextsStatusPending:         "Waiting to be processed",
	TextsStatusProcessing:      "Processing",
	TextsStatusFailed:          "Processing failed",
	TextsStatusComplete:        "Processing complete",
	TextsStatusUnknown:         "Status unknown",
	TextsStatusView:            "View status",

	//edit-form
	TextsEditFormDescription: "Change the name or contents of a text",
	//requires Text.Name string
	TextsEditFormMetaDescription:    `Change the name or file for "%s"`,
	TextsEditFormFileCurrent:        "Current file",
	TextsEditFormChoice:             "Do you want to replace the text?",
	TextsEditFormChoiceKeep:         "Keep text",
	TextsEditFormChoiceText:         "Type or paste new text",
	TextsEditFormChoiceFile:         "Upload a replacement file",
	TextsEditFormError:              "Your text might not have been updated. Try again, or",
	TextsEditFormErrorLabelLink:     "check your text",
	TextsEditFormPrecondition:       "Your changes have not been saved. The text was updated after you opened this page. Before overwriting, check the",
	TextsEditFormPreconditionAnchor: "latest version",
	TextsEditFormActionOverwrite:    "Overwrite text",

	//update
	TextsUpdateFlashSuccess:         "The text has been updated",
	TextsUpdateError:                "Your text was not updated. Try again.",
	TextsUpdateRenderError:          "Your text was updated, but the page could not be displayed.",
	TextsUpdateNotFound:             "Your changes were not saved. This text no longer exists.",
	TextsUpdatePreconditionRequired: "Your changes have not been saved. The request must be conditional using If-Match with current ETag",
	TextsUpdatePreconditionFailed:   "Your changes have not been saved. The texts ETag and ETag given in If-Match do not match.",

	//delete-form
	TextsDeleteFormDescription:      "Confirm the permanent deletion of a text and all derived suggestions",
	TextsDeleteFormTitle:            `Delete "%s"?`,
	TextsDeleteFormMetaDescription:  `Confirm the permanent deletion of "%s" and all derived suggestions`,
	TextsDeleteFormWarningPermanent: `"%s" and all derived suggestions will be permanently deleted`,
	TextsDeleteFormActionLabel:      "Delete text",

	//delete
	TextsDeleteSuccess:              "The text has been deleted",
	TextsDeletePreconditionFailed:   "The text was not deleted. Fetch the latest state and retry with the current ETag in the If-Match header.",
	TextsDeletePreconditionRequired: "The text was not deleted. The request must be conditional using If-Match with the current ETag.",
	TextsDeletePrecondition:         "The text was not deleted because it was modified after you opened the page. Check the latest version before trying again.",
	TextsDeleteNoPrecondition:       "The text was not deleted because its version could not be verified. Review its current details before trying again.",

	//---
	//Processing
	//stages
	ProcessingReadingText:          "Reading text",
	ProcessingCounting:             "Counting words and phrases",
	ProcessingPreparingSuggestions: "Preparing suggestions",
	ProcessingSavingSuggestions:    "Saving suggestions",

	//---
	//suggestions
	SuggestionsTitleFilteredTextID:            `Suggestions for "%s"`,
	SuggestionsAction:                         "Get Suggestions",
	SuggestionsError:                          "Suggestions could not be loaded",
	SuggestionsFilterTextError:                "Cannot filter by the selected text",
	SuggestionsFilterTextNotFound:             "The selected text was not found",
	SuggestionsFilterSourceInvalid:            "Must be a valid text resource path",
	SuggestionsFilterTextProcessingFailed:     "Processing of the selected text failed",
	SuggestionsFilterTextProcessingIncomplete: "Processing of the selected text is not yet complete",
	SuggestionsBackToLast:                     "Return to previous suggestions",
	SuggestionsNoTexts:                        "Add a text first to get suggestions",
	SuggestionsLimitError:                     "Invalid suggestion limit",
	SuggestionsLimitWrongType:                 "Must be a whole number",
	SuggestionsLimitMinimum:                   "Must be at least %d (got %d)",
	SuggestionsLimitMaximum:                   "Must be at most %d (got %d)",

	//---
	//Home
	HomeSubtitle:                 "Upload texts to get autocomplete and next word suggestions",
	HomeMetaDescription:          "Upload text corpora and get n-gram autocomplete and next-word suggestions",
	HomeNavHeading:               "Sections",
	HomeTextsDescription:         "Upload, inspect and manage texts",
	HomeSuggestionsDescription:   "Get autocomplete and next word suggestions",
	HomeDocumentationDescription: "API specifications and documentation",

	//---
	//Docs
	DocsFiles:                         "Files",
	DocsRelsCollectionMetaDescription: "Custom extension link relation types used by the service",
	DocsRelsDeleteFormBodyDescription: "The target resource contains a form for permanently deleting the context resource",
	DocsRelsDeleteFormMetaDescription: "Defines the delete-form link relation type",

	//Problems
	DocsProblemGenericDescription:           "Error with no additional semantics beyond the HTTP status code, plus a localized detail message for this occurrence.",
	DocsProblemValidationDescription:        "The request did not pass validation. See field-level errors.",
	DocsProblemTitleDescription:             "Short summary of the problem type. Constant across occurrences, localized via content negotiation.",
	DocsProblemsFieldErrorsTitle:            "Field-level Errors",
	DocsProblemsFieldErrorsDescription:      "List of field-level validation errors with a stable code, parameters, field name, and localized reason.",
	DocsProblemsFieldErrorNameTitle:         "Name",
	DocsProblemsFieldErrorNameDescription:   "Name of the invalid field or parameter",
	DocsProblemsFieldErrorCodeTitle:         "Code",
	DocsProblemsFieldErrorCodeDescription:   "Stable machine-readable code identifying the violated constraint",
	DocsProblemsFieldErrorParamsTitle:       "Parameters",
	DocsProblemsFieldErrorParamsDescription: "Additional constraint parameters such as limits or expected types",
	DocsProblemsFieldErrorReasonTitle:       "Reason",
	DocsProblemsFieldErrorReasonDescription: "Human-readable localized explanation of the error",

	//service-doc
	DocsDocLinkrelsTitle:                  "Link-Relations",
	DocsDocLinkrelsCaption:                "Link-Relations with Context of %s",
	DocsDocLinkrelsHeadRelation:           "Relation",
	DocsDocLinkrelsHeadTitle:              "Title",
	DocsDocLinkrelsHeadDescription:        "Description",
	DocsDocResponseTypesTitle:             "Response Types",
	DocsDocResponseTypesCaption:           "Supported Response Types for Resource %s",
	DocsDocResponseTypesHeadType:          "Media type",
	DocsDocResponseTypesHeadLabel:         "Label",
	DocsDocResponseTypesHeadExtension:     "File extension",
	DocsDocResponseTypesHeadUsage:         "Usage",
	DocsDocResponseTypesHeadNotes:         "Notes",
	DocsDocResponseTypesHeadReference:     "Reference",
	DocsDocResponseTypesLinkset:           "Links of HTTP-Link and anchors in HTML response",
	DocsDocResponseTypesLinksetJSON:       "Links of HTTP-Link and anchors in HTML response in JSON linkset Format",
	DocsServiceDocDescription:             "Human readable documentation of the application",
	DocsServiceDescDescription:            "Machine parseable description of the API",
	DocsDocDescription:                    "Human-readable documentation for this resource",
	DocsDescDescription:                   "Machine-readable OpenAPI specification for this resource",
	DocsDocHomeDescription:                "Root-URL, entrypoint and home page of the service",
	DocsDocHomeHTML:                       "Contains a short description of the application and links to the texts-collection, the suggestions page as well as the service-doc",
	DocsDocHomeRelTextsCollection:         "Collection of texts feeding the suggestions and link to the create-form",
	DocsDocHomeRelSuggestions:             "Page for writing a text, getting applicable next-word and autocomplete suggestions based on texts",
	DocsDocTextsCollectionDescription:     "Requestable Representations contain a list of links to all existing texts items. The HTML representation further contains a link to the create-form for a texts item. POST to the texts-collection to request the creation of a new texts item.",
	DocsDocTextsCollectionPostDescription: "Creates a new Text and queues it for background processing.",
	DocsDocTextsCollectionHTML:            "Contains a link to the texts create-form and a list of links to the text items",
	DocsDocTextsCollectionRelItem:         "Individual text item in the collection",
	DocsDocTextsCreateFormRel:             "HTML form to upload or paste a new text",
	DocsDocTextsCreateFormRelCollection:   "Back to the texts collection",
	DocsDocTextsItemRelCollection:         "Collection containing all texts",
	DocsDocTextsItemRelEnclosure:          "Raw plain-text file content of this text",
	DocsDocTextsItemRelStatus:             "Processing status and live progress of this text",
	DocsDocTextsItemRelEditForm:           "HTML form to edit this text",
	DocsDocTextsItemRelDeleteForm:         "HTML confirmation form to delete this text",
	DocsDocTextsItemRelSearch:             "Autocomplete suggestions filtered to this text",
	DocsDocTextsEditFormRelItem:           "Text item being edited",
	DocsDocTextsDeleteFormRelItem:         "Text item to be deleted",
	DocsDocTextsEnclosureRelItem:          "Parent text item of this file",
	DocsDocTextsStatusRelItem:             "Text item whose status is reported",
	DocsDocMethods:                        "Allowed methods",
	DocsDocPathParamsTitle:                "Path Parameters",
	DocsDocQueryParamsTitle:               "Query Parameters",
	DocsQuerySuggestionsText:              "Input text; a trailing partial word triggers autocomplete, trailing whitespace triggers next-word suggestions",
	DocsQuerySuggestionsSource:            "Filter suggestions to a single completed text by its resource path",
	DocsQuerySuggestionsLimit:             "Maximum number of suggestions to return",
	DocsQuerySuggestionsNext:              "HTML-only helper that redirects to the canonical text query with the chosen suggestion appended",
	DocsQueryTextsFileDownload:            "When present, responds with Content-Disposition: attachment instead of inline",
	DocsQueryTextsCreateFormText:          "Pre-fills the text input field of the HTML create form",
	DocsSuggestionsConflictDescription:    "The selected text is not ready for suggestions (pending, processing, or failed)",
	DocsDocOperationsTitle:                "Operations",
	DocsDocCacheControl:                   "Cache-Control",
	DocsDocSchema:                         "Schema",
	DocsDocMaxSize:                        "Max size",
	DocsDocPreferences:                    "Preferences",
	DocsDocRedirect:                       "Redirect",
	DocsDocFieldsHeadName:                 "Field",
	DocsDocFieldsHeadRequired:             "Required",
	DocsDocFieldsHeadType:                 "Type",
	DocsDocFieldsHeadConstraints:          "Constraints",
	DocsDocFieldsHeadDescription:          "Description",

	//constraints
	DocsConstraintsNotBlank:      "not blank",
	DocsConstraintsMinCodePoints: "min. %d codepoints",
	DocsConstraintsMaxCodePoints: "max. %d codepoints",
	DocsConstraintsPattern:       "pattern: %s",
	DocsConstraintsMinimum:       "min. %d",
	DocsConstraintsMaximum:       "max. %d",
	DocsConstraintsMinBytes:      "min. %s",
	DocsConstraintsMaxBytes:      "max. %s",
	DocsConstraintsMinWords:      "min. %s words",
	DocsConstraintsMaxWords:      "max. %s words",
	DocsConstraintsEncoding:      "encoding: %s",
	DocsConstraintsSafeFilename:  "safe filename",
	DocsConstraintsSha256Hex:     "SHA-256 hex",
	DocsConstraintsFormat:       "format: %s",
	DocsConstraintsDefault:      "default: %s",
}
