package i18n

const (
	//App-wide
	ApplicationName Key = "ApplicationName"

	//---
	//Shared
	//eg. for (POST) fetch throwing, unsure if succeeded
	CommonErrorService Key = "CommonErrorService"
	//same url href anchor label
	CommonAnchorNewTab Key = "CommonAnchorNewTab"
	CommonNoteThisPage Key = "CommonNoteThisPage"
	CommonYes          Key = "CommonYes"
	CommonNo           Key = "CommonNo"
	//Actions
	CommonActionCancel              Key = "CommonActionCancel"
	CommonActionEdit                Key = "CommonActionEdit"
	CommonActionDelete              Key = "CommonActionDelete"
	CommonActionSaveChanges         Key = "CommonActionSaveChanges"
	CommonActionChooseLanguage      Key = "CommonActionChooseLanguage"
	CommonActionChooseReturn        Key = "CommonActionChooseReturn"
	CommonActionChooseReturnApplied Key = "CommonActionChooseReturnApplied"
	CommonActionDownload            Key = "CommonActionDownload"
	//Warnings and Notification
	CommonNotificationInfo     Key = "CommonNotificationInfo"
	CommonNotificationSuccess  Key = "CommonNotificationSuccess"
	CommonNotificationWarning  Key = "CommonNotificationWarning"
	CommonWarningNoUndo        Key = "CommonWarningNoUndo"
	CommonErrorSummaryTitle    Key = "CommonErrorSummaryTitle"
	CommonErrorMessagePrefixSR Key = "CommonErrorMessagePrefixSR"
	CommonErrorUnknown         Key = "CommonErrorUnknown"
	//requires fieldname string
	CommonErrorAdditionalProperties Key = "CommonErrorAdditionalProperties"

	//counting words
	//requires language aware formatted max words strings
	CommonCountWordsInfo         Key = "CommonCountWordsInfo"
	CommonCountWordsRemainingOne Key = "CommonCountWordsRemainingOne"
	//requires remaining words count int
	CommonCountWordsRemainingOther Key = "CommonCountWordsRemainingOther"
	CommonCountWordsToomanyOne     Key = "CommonCountWordsToomanyOne"
	//requires exceeding words count int
	CommonCountWordsToomanyOther Key = "CommonCountWordsToomanyOther"
	//advisory count only, requires field-specific phrasing for count exceeding
	//requires language aware formatted max words strings
	CommonCountWordsOne Key = "CommonCountWordsOne"
	//requires language aware formatted max words strings
	CommonCountWordsOther Key = "CommonCountWordsOther"

	//Type Labels
	CommonTypeLabelPlainText      Key = "CommonTypeLabelPlainText"
	CommonTypeLabelMultipartForm  Key = "CommonTypeLabelMultipartForm"
	CommonTypeLabelURLEncodedForm Key = "CommonTypeLabelURLEncodedForm"

	//---
	//Navigation
	//General
	NavigationSkipToMainContent Key = "NavigationSkipToMainContent"
	NavigationBreadcrumb        Key = "NavigationBreadcrumb"
	NavigationBack              Key = "NavigationBack"
	//Pagetitles
	NavigationHome                Key = "NavigationHome"
	NavigationTextsCollection     Key = "NavigationTextsCollection"
	NavigationTextsCreateForm     Key = "NavigationTextsCreateForm"
	NavigationTextsItem           Key = "NavigationTextsItem"
	NavigationTextsStatus         Key = "NavigationTextsStatus"
	NavigationSuggestions         Key = "NavigationSuggestions"
	NavigationDocumentation       Key = "NavigationDocumentation"
	NavigationDocsSchemas         Key = "NavigationDocsSchemas"
	NavigationDocsProblemsGeneric Key = "NavigationDocsProblemsGeneric"
	NavigationDocsProblemsErrors  Key = "NavigationDocsProblemsErrors"
	NavigationDocsProblemsError   Key = "NavigationDocsProblemsError"
	NavigationDocsRels            Key = "NavigationDocsRels"
	NavigationDocsDeleteForm      Key = "NavigationDocsDeleteForm"
	NavigationDocsSpecs           Key = "NavigationDocsSpecs"
	NavigationDocsTextsEditForm   Key = "NavigationDocsTextsEditForm"
	NavigationDocsTextsDeleteForm Key = "NavigationDocsTextsDeleteForm"

	//---
	//HTTP
	//Redirects
	//303
	HTTPRedirectSeeOther        Key = "HTTPRedirectSeeOther"
	HTTPRedirectMetaDescription Key = "HTTPRedirectMetaDescription"
	HTTPRedirectAnchorLabel     Key = "HTTPRedirectAnchorLabel"

	//OpenAPI description
	HTTPNotModified          Key = "HTTPNotModified"
	HTTPNoContentEventStream Key = "HTTPNoContentEventStream"
	HTTPETag                 Key = "HTTPETag"
	HTTPETagStrong Key = "HTTPETagStrong"
	//requires strong media types string
	HTTPETagStrongFor Key = "HTTPETagStrongFor"
	HTTPLink          Key = "HTTPLink"

	//Errors
	//400
	HTTPErrorRequestBodyNotAllowed Key = "HTTPErrorRequestBodyNotAllowed"
	HTTPErrorBodyNotParseable      Key = "HTTPErrorBodyNotParseable"
	//404
	HTTPErrorNotFound            Key = "HTTPErrorNotFound"
	HTTPErrorNotFoundDescription Key = "HTTPErrorNotFoundDescription"
	//406
	HTTPErrorNotAcceptable            Key = "HTTPErrorNotAcceptable"
	HTTPErrorNotAcceptableDescription Key = "HTTPErrorNotAcceptableDescription"
	//requires supported mediatypes.Types
	HTTPErrorNotAcceptableAvailable Key = "HTTPErrorNotAcceptableAvailable"
	//412
	HTTPErrorPreconditionFailedDescription Key = "HTTPErrorPreconditionFailedDescription"
	//413
	HTTPErrorContentTooLargeDescription Key = "HTTPErrorContentTooLargeDescription"
	//requires max content size fmt string
	HTTPErrorContentTooLargeMaxSize Key = "HTTPErrorContentTooLargeMaxSize"
	//415
	HTTPErrorUnsupportedMediaType                Key = "HTTPErrorUnsupportedMediaType"
	HTTPErrorUnsupportedMediaTypeMetaDescription Key = "HTTPErrorUnsupportedMediaTypeMetaDescription"
	//requires provided mediatypes.Type, supported mediatypes.Types
	HTTPErrorUnsupportedMediaTypeDescription Key = "HTTPErrorUnsupportedMediaTypeDescription"
	//428
	HTTPErrorPreconditionRequiredDescription Key = "HTTPErrorPreconditionRequiredDescription"
	//500
	HTTPErrorInternalServerErrorMetaDescription Key = "HTTPErrorInternalServerErrorMetaDescription"
	HTTPErrorInternalServerErrorTryAgain        Key = "HTTPErrorInternalServerErrorTryAgain"

	//---
	//Texts
	//Fields
	//Name
	TextsFieldName Key = "TextsFieldName"
	//requires maxCodePoints int
	TextsFieldNameHint     Key = "TextsFieldNameHint"
	TextsFieldNameRequired Key = "TextsFieldNameRequired"
	//requires maxCodePoints int
	TextsFieldNameMaxCodePoints Key = "TextsFieldNameMaxCodePoints"
	//File
	TextsFieldFile Key = "TextsFieldFile"
	//requires maxBytes in MB int
	TextsFieldFileHint    Key = "TextsFieldFileHint"
	TextsFieldFileMissing Key = "TextsFieldFileMissing"
	//requires minWords int
	TextsFieldFileMinWords Key = "TextsFieldFileMinWords"
	//requires maxBytes in MB int
	TextsFieldFileMaxBytes            Key = "TextsFieldFileMaxBytes"
	TextsFieldFileInvalidNotParseable Key = "TextsFieldFileInvalidNotParseable"
	TextsFieldFileInvalidUTF8         Key = "TextsFieldFileInvalidUTF8"
	TextsFieldFileInvalidTXT          Key = "TextsFieldFileInvalidTXT"
	//Text
	TextsFieldText Key = "TextsFieldText"
	//requires wordlimit max as language-aware (decimal separator) formatted string
	TextsFieldTextHint Key = "TextsFieldTextHint"
	//requires maxBytes in MB int, advisory text no-js only (gets hidden in favor of wordcount)
	TextsFieldTextHintMB  Key = "TextsFieldTextHintMB"
	TextsFieldTextMissing Key = "TextsFieldTextMissing"
	//requires wordlimit min int
	TextsFieldTextMinWords Key = "TextsFieldTextMinWords"
	//requires maxBytes in MB int
	TextsFieldTextMaxBytes    Key = "TextsFieldTextMaxBytes"
	TextsFieldTextInvalidUTF8 Key = "TextsFieldTextInvalidUTF8"
	//advise to upload file instead when typing more than max words
	//requires maxBytes in MB int
	TextsFieldTextInfo Key = "TextsFieldTextInfo"
	//advisory js only
	TextsFieldTextWordsOver Key = "TextsFieldTextWordsOver"

	//api
	//Name
	TextsFieldNameType        Key = "TextsFieldNameType"
	TextsFieldNameInvalidUTF8 Key = "TextsFieldNameInvalidUTF8"
	//Filename
	TextsFieldFileNameRequired Key = "TextsFieldFileNameRequired"
	//requires minCodePoints int
	TextsFieldFilenameMinCodePoints Key = "TextsFieldFilenameMinCodePoints"
	//requires maxBytes int
	TextsFieldFilenameMaxBytes    Key = "TextsFieldFilenameMaxBytes"
	TextsFieldFilenamePattern     Key = "TextsFieldFilenamePattern"
	TextsFieldFilenameInvalid     Key = "TextsFieldFilenameInvalid"
	TextsFieldFilenameType        Key = "TextsFieldFilenameType"
	TextsFieldFilenameInvalidUTF8 Key = "TextsFieldFilenameInvalidUTF8"
	//readonly
	TextsFieldFilesizeReadOnly Key = "TextsFieldFilesizeReadOnly"
	TextsFieldFilehashReadOnly Key = "TextsFieldFilehashReadOnly"

	//collection
	TextsCollectionMetaDescription Key = "TextsCollectionMetaDescription"
	TextsCollectionActionLabel     Key = "TextsCollectionActionLabel"

	//create-form
	TextsCreateFormMetaDescription Key = "TextsCreateFormMetaDescription"
	TextsCreateFormChoice          Key = "TextsCreateFormChoice"
	TextsCreateFormChoiceText      Key = "TextsCreateFormChoiceText"
	TextsCreateFormChoiceFile      Key = "TextsCreateFormChoiceFile"
	TextsCreateFormUnselected      Key = "TextsCreateFormUnselected"
	TextsCreateFormActionLabel     Key = "TextsCreateFormActionLabel"
	//fetch threw on POST, outcome unknown, append anchor with TextsCreateFormErrorLabelLink
	TextsCreateFormError Key = "TextsCreateFormError"
	//link to Collection, tell user to check texts
	TextsCreateFormErrorLabelLink Key = "TextsCreateFormErrorLabelLink"

	//create
	TextsCreateFlashSuccess Key = "TextsCreateFlashSuccess"
	TextsCreateError        Key = "TextsCreateError"
	TextsCreateRenderError  Key = "TextsCreateRenderError"

	//item
	TextsItemDescription Key = "TextsItemDescription"
	//requires Text.Name string
	TextsItemMetaDescription     Key = "TextsItemMetaDescription"
	TextsItemDialogDeleteKeep    Key = "TextsItemDialogDeleteKeep"
	TextsItemSeeStatus           Key = "TextsItemSeeStatus"
	TextsItemGetSuggestions      Key = "TextsItemGetSuggestions"
	TextsItemRefreshForWordcount Key = "TextsItemRefreshForWordcount"
	TextsItemManage              Key = "TextsItemManage"

	//file
	TextsFileDescription Key = "TextsFileDescription"

	//status
	TextsStatusDescription Key = "TextsStatusDescription"
	//requires Text.Name string
	TextsStatusTitle Key = "TextsStatusTitle"
	//requires Text.Name string
	TextsStatusMetaDescription Key = "TextsStatusMetaDescription"
	TextsStatusPending         Key = "TextsStatusPending"
	TextsStatusProcessing      Key = "TextsStatusProcessing"
	TextsStatusFailed          Key = "TextsStatusFailed"
	TextsStatusComplete        Key = "TextsStatusComplete"
	TextsStatusUnknown         Key = "TextsStatusUnknown"
	TextsStatusView            Key = "TextsStatusView"

	//edit-form
	TextsEditFormDescription Key = "TextsEditFormDescription"
	//requires Text.Name string
	TextsEditFormTitle Key = "TextsEditFormTitle"
	//requires Text.Name string
	TextsEditFormMetaDescription Key = "TextsEditFormMetaDescription"
	TextsEditFormChoice          Key = "TextsEditFormChoice"
	TextsEditFormChoiceKeep      Key = "TextsEditFormChoiceKeep"
	TextsEditFormChoiceText      Key = "TextsEditFormChoiceText"
	TextsEditFormChoiceFile      Key = "TextsEditFormChoiceFile"
	TextsEditFormFileCurrent     Key = "TextsEditFormFileCurrent"
	//fetch threw on POST, outcome unknown, append anchor with TextsCreateFormErrorLabelLink
	TextsEditFormError Key = "TextsEditFormError"
	//link to Item, tell user to check item, requires Text.ID int64
	TextsEditFormErrorLabelLink Key = "TextsEditFormErrorLabelLink"
	//precondition/conflict
	TextsEditFormPrecondition       Key = "TextsEditFormPrecondition"
	TextsEditFormPreconditionAnchor Key = "TextsEditFormPreconditionAnchor"
	TextsEditFormActionOverwrite    Key = "TextsEditFormActionOverwrite"

	//update
	TextsUpdateFlashSuccess Key = "TextsUpdateFlashSuccess"
	TextsUpdateError        Key = "TextsUpdateError"
	TextsUpdateRenderError  Key = "TextsUpdateRenderError"
	TextsUpdateNotFound     Key = "TextsUpdateNotFound"
	//api-client
	TextsUpdatePreconditionRequired Key = "TextsUpdatePreconditionRequired"
	//api-client
	TextsUpdatePreconditionFailed Key = "TextsUpdatePreconditionFailed"

	//delete-form
	TextsDeleteFormDescription Key = "TextsDeleteFormDescription"
	//requires Text.Name string
	TextsDeleteFormTitle Key = "TextsDeleteFormTitle"
	//requires Text.Name string
	TextsDeleteFormMetaDescription Key = "TextsDeleteFormMetaDescription"
	//requires Text.Name string prended
	TextsDeleteFormWarningPermanent Key = "TextsDeleteFormWarningPermanent"
	TextsDeleteFormActionLabel      Key = "TextsDeleteFormActionLabel"
	//requires Text.Name string

	//delete
	TextsDeleteSuccess Key = "TextsDeleteSuccess"
	//api-client
	TextsDeletePreconditionFailed Key = "TextsDeletePreconditionFailed"
	//api-client
	TextsDeletePreconditionRequired Key = "TextsDeletePreconditionRequired"
	//html
	TextsDeletePrecondition Key = "TextsDeletePrecondition"
	//html, shouldnt happen
	TextsDeleteNoPrecondition Key = "TextsDeleteNoPrecondition"

	//---
	//Processing
	//stages
	ProcessingReadingText          Key = "ProcessingReadingText"
	ProcessingCounting             Key = "ProcessingCounting"
	ProcessingPreparingSuggestions Key = "ProcessingPreparingSuggestions"
	ProcessingSavingSuggestions    Key = "ProcessingSavingSuggestions"

	//---
	//suggestions
	//requires textID int(64)
	SuggestionsTitleFilteredTextID Key = "SuggestionsTitleFilteredTextID"
	SuggestionsAction              Key = "SuggestionsAction"
	SuggestionsError               Key = "SuggestionsError"
	SuggestionsFilterTextError     Key = "SuggestionsFilterTextError"
	SuggestionsFilterTextNotFound             Key = "SuggestionsFilterTextNotFound"
	SuggestionsFilterSourceInvalid            Key = "SuggestionsFilterSourceInvalid"
	SuggestionsFilterTextProcessingFailed     Key = "SuggestionsFilterTextProcessingFailed"
	SuggestionsFilterTextProcessingIncomplete Key = "SuggestionsFilterTextProcessingIncomplete"
	SuggestionsBackToLast                     Key = "SuggestionsBackToLast"
	SuggestionsNoTexts                        Key = "SuggestionsNoTexts"
	SuggestionsLimitError                     Key = "SuggestionsLimitError"
	SuggestionsLimitWrongType                 Key = "SuggestionsLimitWrongType"
	//requires min, actual int64
	SuggestionsLimitMinimum Key = "SuggestionsLimitMinimum"
	//requires max, actual int64
	SuggestionsLimitMaximum Key = "SuggestionsLimitMaximum"

	//---
	//Home
	HomeSubtitle                 Key = "HomeSubtitle"
	HomeMetaDescription          Key = "HomeMetaDescription"
	HomeNavHeading               Key = "HomeNavHeading"
	HomeTextsDescription         Key = "HomeTextsDescription"
	HomeSuggestionsDescription   Key = "HomeSuggestionsDescription"
	HomeDocumentationDescription Key = "HomeDocumentationDescription"

	//---
	//Docs
	DocsFiles Key = "DocsFiles"
	//rels
	DocsRelsCollectionMetaDescription Key = "DocsRelsCollectionMetaDescription"
	DocsRelsDeleteFormBodyDescription Key = "DocsRelsDeleteFormBodyDescription"
	DocsRelsDeleteFormMetaDescription Key = "DocsRelsDeleteFormMetaDescription"

	//Problems
	DocsProblemGenericDescription      Key = "DocsProblemGenericDescription"
	DocsProblemValidationDescription   Key = "DocsProblemValidationDescription"
	DocsProblemTitleDescription        Key = "DocsProblemTitleDescription"
	DocsProblemsFieldErrorsTitle       Key = "DocsProblemsFieldErrorsTitle"
	DocsProblemsFieldErrorsDescription Key = "DocsProblemsFieldErrorsDescription"
	//extensions
	DocsProblemsFieldErrorNameTitle         Key = "DocsProblemsFieldErrorNameTitle"
	DocsProblemsFieldErrorNameDescription   Key = "DocsProblemsFieldErrorNameDescription"
	DocsProblemsFieldErrorCodeTitle         Key = "DocsProblemsFieldErrorCodeTitle"
	DocsProblemsFieldErrorCodeDescription   Key = "DocsProblemsFieldErrorCodeDescription"
	DocsProblemsFieldErrorParamsTitle       Key = "DocsProblemsFieldErrorParamsTitle"
	DocsProblemsFieldErrorParamsDescription Key = "DocsProblemsFieldErrorParamsDescription"
	DocsProblemsFieldErrorReasonTitle       Key = "DocsProblemsFieldErrorReasonTitle"
	DocsProblemsFieldErrorReasonDescription Key = "DocsProblemsFieldErrorReasonDescription"

	//HTML/Markdown (service-doc)
	DocsDocLinkrelsTitle Key = "DocsDocLinkrelsTitle"
	//requires title of context (resource) string
	DocsDocLinkrelsCaption         Key = "DocsDocLinkrelsCaption"
	DocsDocLinkrelsHeadRelation    Key = "DocsDocLinkrelsHeadRelation"
	DocsDocLinkrelsHeadTitle       Key = "DocsDocLinkrelsHeadTitle"
	DocsDocLinkrelsHeadDescription Key = "DocsDocLinkrelsHeadDescription"
	DocsDocResponseTypesTitle      Key = "DocsDocResponseTypesTitle"
	//requires title of context (resource) string
	DocsDocResponseTypesCaption           Key = "DocsDocResponseTypesCaption"
	DocsDocResponseTypesHeadType          Key = "DocsDocResponseTypesHeadType"
	DocsDocResponseTypesHeadLabel         Key = "DocsDocResponseTypesHeadLabel"
	DocsDocResponseTypesHeadExtension     Key = "DocsDocResponseTypesHeadExtension"
	DocsDocResponseTypesHeadUsage         Key = "DocsDocResponseTypesHeadUsage"
	DocsDocResponseTypesHeadNotes         Key = "DocsDocResponseTypesHeadNotes"
	DocsDocResponseTypesHeadReference     Key = "DocsDocResponseTypesHeadReference"
	DocsDocResponseTypesLinkset           Key = "DocsDocResponseTypesLinkset"
	DocsDocResponseTypesLinksetJSON       Key = "DocsDocResponseTypesLinksetJSON"
	DocsServiceDocDescription             Key = "DocsServiceDocDescription"
	DocsServiceDescDescription            Key = "DocsServiceDescDescription"
	DocsDocDescription                    Key = "DocsDocDescription"
	DocsDescDescription                   Key = "DocsDescDescription"
	DocsDocHomeDescription                Key = "DocsDocHomeDescription"
	DocsDocHomeHTML                       Key = "DocsDocHomeHTML"
	DocsDocHomeRelSuggestions             Key = "DocsDocHomeRelSuggestions"
	DocsDocHomeRelTextsCollection         Key = "DocsDocHomeRelTextsCollection"
	DocsDocTextsCollectionDescription     Key = "DocsDocTextsCollectionDescription"
	DocsDocTextsCollectionHTML            Key = "DocsDocTextsCollectionHTML"
	DocsDocTextsCollectionPostDescription Key = "DocsDocTextsCollectionPostDescription"
	DocsDocTextsCollectionRelItem         Key = "DocsDocTextsCollectionRelItem"
	DocsDocTextsCreateFormRel             Key = "DocsDocTextsCreateFormRel"
	DocsDocTextsCreateFormRelCollection   Key = "DocsDocTextsCreateFormRelCollection"
	DocsDocTextsItemRelCollection         Key = "DocsDocTextsItemRelCollection"
	DocsDocTextsItemRelEnclosure          Key = "DocsDocTextsItemRelEnclosure"
	DocsDocTextsItemRelStatus             Key = "DocsDocTextsItemRelStatus"
	DocsDocTextsItemRelEditForm           Key = "DocsDocTextsItemRelEditForm"
	DocsDocTextsItemRelDeleteForm         Key = "DocsDocTextsItemRelDeleteForm"
	DocsDocTextsItemRelSearch             Key = "DocsDocTextsItemRelSearch"
	DocsDocTextsEditFormRelItem           Key = "DocsDocTextsEditFormRelItem"
	DocsDocTextsDeleteFormRelItem         Key = "DocsDocTextsDeleteFormRelItem"
	DocsDocTextsEnclosureRelItem          Key = "DocsDocTextsEnclosureRelItem"
	DocsDocTextsStatusRelItem             Key = "DocsDocTextsStatusRelItem"
	DocsDocMethods                        Key = "DocsDocMethods"
	DocsDocPathParamsTitle                Key = "DocsDocPathParamsTitle"
	DocsDocQueryParamsTitle               Key = "DocsDocQueryParamsTitle"
	DocsQuerySuggestionsText              Key = "DocsQuerySuggestionsText"
	DocsQuerySuggestionsSource            Key = "DocsQuerySuggestionsSource"
	DocsQuerySuggestionsLimit             Key = "DocsQuerySuggestionsLimit"
	DocsQuerySuggestionsNext              Key = "DocsQuerySuggestionsNext"
	DocsQueryTextsFileDownload            Key = "DocsQueryTextsFileDownload"
	DocsQueryTextsCreateFormText          Key = "DocsQueryTextsCreateFormText"
	DocsSuggestionsConflictDescription    Key = "DocsSuggestionsConflictDescription"
	DocsDocOperationsTitle                Key = "DocsDocOperationsTitle"
	DocsDocCacheControl                   Key = "DocsDocCacheControl"
	DocsDocSchema                         Key = "DocsDocSchema"
	DocsDocMaxSize                        Key = "DocsDocMaxSize"
	DocsDocPreferences                    Key = "DocsDocPreferences"
	DocsDocRedirect                       Key = "DocsDocRedirect"
	DocsDocFieldsHeadName                 Key = "DocsDocFieldsHeadName"
	DocsDocFieldsHeadRequired             Key = "DocsDocFieldsHeadRequired"
	DocsDocFieldsHeadType                 Key = "DocsDocFieldsHeadType"
	DocsDocFieldsHeadConstraints          Key = "DocsDocFieldsHeadConstraints"
	DocsDocFieldsHeadDescription          Key = "DocsDocFieldsHeadDescription"

	//cosntraints & errors
	DocsConstraintsNotBlank Key = "DocsConstraintsNotBlank"
	//requires min Codepoints int
	DocsConstraintsMinCodePoints Key = "DocsConstraintsMinCodePoints"
	//requires max Codepoints int
	DocsConstraintsMaxCodePoints Key = "DocsConstraintsMaxCodePoints"
	//requires pattern string
	DocsConstraintsPattern Key = "DocsConstraintsPattern"
	//requires minimum int64
	DocsConstraintsMinimum Key = "DocsConstraintsMinimum"
	//requires maximum int64
	DocsConstraintsMaximum Key = "DocsConstraintsMaximum"
	//requires formatted bytes string
	DocsConstraintsMinBytes Key = "DocsConstraintsMinBytes"
	//requires formatted bytes string
	DocsConstraintsMaxBytes Key = "DocsConstraintsMaxBytes"
	//requires formatted word count string
	DocsConstraintsMinWords Key = "DocsConstraintsMinWords"
	//requires formatted word count string
	DocsConstraintsMaxWords Key = "DocsConstraintsMaxWords"
	//requires encoding string
	DocsConstraintsEncoding     Key = "DocsConstraintsEncoding"
	DocsConstraintsSafeFilename Key = "DocsConstraintsSafeFilename"
	DocsConstraintsSha256Hex    Key = "DocsConstraintsSha256Hex"
	//requires format string
	DocsConstraintsFormat Key = "DocsConstraintsFormat"
	//requires formatted default value string
	DocsConstraintsDefault Key = "DocsConstraintsDefault"
)
