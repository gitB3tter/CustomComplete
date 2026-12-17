package i18n

var translationsDe = map[Key]string{
	//App-weit
	ApplicationName: "CustomComplete",

	//---
	//Geteilt
	CommonErrorService:              "Es gibt ein Problem mit dem Dienst",
	CommonAnchorNewTab:              "(öffnet in neuem Tab)",
	CommonActionCancel:              "Abbrechen",
	CommonActionEdit:                "Bearbeiten",
	CommonActionDelete:              "Löschen",
	CommonActionSaveChanges:         "Änderungen speichern",
	CommonActionChooseLanguage:      "Sprache wählen",
	CommonActionChooseReturn:        "Antwortpräferenz wählen",
	CommonActionChooseReturnApplied: "Angewendete Antwortpräferenz",
	CommonYes:                       "Ja",
	CommonNo:                        "Nein",

	//Warnungen und Benachrichtigungen
	CommonNotificationInfo:          "Wichtig",
	CommonNotificationSuccess:       "Erfolg",
	CommonNotificationWarning:       "Warnung",
	CommonWarningNoUndo:             "Diese Aktion kann nicht rückgängig gemacht werden",
	CommonErrorSummaryTitle:         "Es ist ein Problem aufgetreten",
	CommonErrorMessagePrefixSR:      "Fehler",
	CommonErrorUnknown:              "Ein unbekannter Fehler ist aufgetreten",
	CommonErrorAdditionalProperties: "Unbekanntes Feld %s",

	//Wortanzahl (nur JS)
	CommonCountWordsInfo:           "Sie können bis zu %s Wörter eingeben",
	CommonCountWordsRemainingOne:   "Noch 1 Wort verfügbar",
	CommonCountWordsRemainingOther: "Noch %d Wörter verfügbar",
	CommonCountWordsToomanyOne:     "1 Wort zu viel",
	CommonCountWordsToomanyOther:   "%d Wörter zu viel",
	CommonCountWordsOne:            "1 Wort",
	CommonCountWordsOther:          "%s Wörter",

	//Anhang
	CommonNoteThisPage:            "(diese Seite)",
	CommonTypeLabelPlainText:      "Textdatei",
	CommonTypeLabelMultipartForm:  "Multipart-Formulardaten",
	CommonTypeLabelURLEncodedForm: "URL-kodiertes Formular",
	CommonActionDownload:          "Herunterladen",

	//---
	//Navigation
	NavigationSkipToMainContent:   "Zum Hauptinhalt springen",
	NavigationBreadcrumb:          "Navigationspfad",
	NavigationBack:                "Zurück",
	NavigationHome:                "Startseite",
	NavigationTextsCollection:     "Texte",
	NavigationTextsCreateForm:     "Text hinzufügen",
	TextsStatusTitle:              `Status von "%s"`,
	TextsEditFormTitle:            `"%s" bearbeiten`,
	NavigationSuggestions:         "Vorschläge",
	NavigationDocumentation:       "Dokumentation",
	NavigationDocsSchemas:         "Schema",
	NavigationDocsProblemsGeneric: "Allgemein",
	NavigationDocsProblemsErrors:  "Fehler",
	NavigationDocsProblemsError:   "Fehler",
	NavigationDocsRels:            "Erweiterungs-Link-Beziehungen",
	NavigationDocsDeleteForm:      "delete-form",
	NavigationDocsSpecs:           "OpenAPI-Spezifikation",
	NavigationTextsItem:           "Text - Element",
	NavigationTextsStatus:         "Status",
	NavigationDocsTextsEditForm:   "Text bearbeiten",
	NavigationDocsTextsDeleteForm: "Text löschen",

	//HTTP
	//303
	HTTPRedirectSeeOther:        "Weiterleitung zum Ergebnis",
	HTTPRedirectMetaDescription: "Sie werden zu einer anderen Seite weitergeleitet",
	HTTPRedirectAnchorLabel:     "Weiter zur nächsten Seite",

	//OpenAPI-Beschreibungen
	HTTPNotModified:          "Diese Ressource wurde nicht verändert",
	HTTPNoContentEventStream: "Keine weiteren Ereignisse (Event-Stream beendet)",
	HTTPETag:                 "Entity-Tag der Repräsentation",
	HTTPETagStrong:           "Starkes Entity-Tag",
	HTTPETagStrongFor:        "Entity-Tag (stark für %s)",
	HTTPLink:                 "Verwandte Ressourcen und alternative Repräsentationen",

	//400
	HTTPErrorRequestBodyNotAllowed: "Diese Anfrage darf keinen Anfrage-Body enthalten",
	HTTPErrorBodyNotParseable:      "Der Inhalt der Anfrage konnte nicht gelesen werden",
	//404
	HTTPErrorNotFound:            "Seite nicht gefunden",
	HTTPErrorNotFoundDescription: "Wenn Sie die Webadresse eingegeben haben, überprüfen Sie die Schreibweise. Wenn Sie die Adresse eingefügt haben, prüfen Sie, ob sie vollständig ist.",
	//406
	HTTPErrorNotAcceptable:            "Angefragtes Format nicht verfügbar",
	HTTPErrorNotAcceptableDescription: "Diese Ressource ist in keinem der angefragten Formate verfügbar.",
	HTTPErrorNotAcceptableAvailable:   "Verfügbare Formate: %s",
	//412
	HTTPErrorPreconditionFailedDescription: "Ihre Änderungen wurden nicht gespeichert. Das aktuelle ETag stimmt nicht mit dem übergebenen ETag überein.",
	//413
	HTTPErrorContentTooLargeDescription: "Reduzieren Sie die gesendete Datenmenge und versuchen Sie es erneut.",
	HTTPErrorContentTooLargeMaxSize:     "Die maximale Anfragegröße beträgt %s",
	//415
	HTTPErrorUnsupportedMediaType:                "Medientyp nicht unterstützt",
	HTTPErrorUnsupportedMediaTypeDescription:     "Die Anfrage verwendet den Medientyp %s. Unterstützte Medientypen: %s",
	HTTPErrorUnsupportedMediaTypeMetaDescription: "Der Medientyp der gesendeten Daten wird nicht unterstützt",
	//428
	HTTPErrorPreconditionRequiredDescription: "Ihre Änderungen wurden nicht gespeichert. Die Anfrage muss das aktuelle ETag im If-Match-Header mitsenden.",
	//500
	HTTPErrorInternalServerErrorMetaDescription: "Ein interner Serverfehler ist aufgetreten.",
	HTTPErrorInternalServerErrorTryAgain:        "Versuchen Sie es später erneut.",

	//---
	//Texte
	//Felder
	//Name
	TextsFieldName:              "Name",
	TextsFieldNameHint:          "Zum Beispiel Faust. Maximal %d Zeichen",
	TextsFieldNameRequired:      "Geben Sie einen Namen ein",
	TextsFieldNameMaxCodePoints: "Der Name darf maximal %d Zeichen lang sein",
	//Datei
	TextsFieldFile:                    "Datei",
	TextsFieldFileHint:                "Normale Textdatei (.txt, UTF-8), maximal %d MB",
	TextsFieldFileMissing:             "Wählen Sie eine Datei aus",
	TextsFieldFileMinWords:            "Die ausgewählte Datei muss mindestens %d Wörter enthalten",
	TextsFieldFileMaxBytes:            "Die ausgewählte Datei darf maximal %d MB groß sein",
	TextsFieldFileInvalidUTF8:         "Die ausgewählte Datei muss eine UTF-8-kodierte Textdatei sein",
	TextsFieldFileInvalidTXT:          "Die ausgewählte Datei muss eine Textdatei (.txt) sein",
	TextsFieldFileInvalidNotParseable: "Die ausgewählte Datei konnte nicht gelesen werden. Wählen Sie die Datei erneut aus",
	//Text
	TextsFieldText:            "Text",
	TextsFieldTextHint:        "Geben oder fügen Sie Ihren Text hier ein. Ab %s Wörtern empfehlen wir den Datei-Upload",
	TextsFieldTextHintMB:      "Maximal %d MB",
	TextsFieldTextMissing:     "Geben Sie einen Text ein",
	TextsFieldTextMinWords:    "Der Text muss mindestens %d Wörter enthalten",
	TextsFieldTextMaxBytes:    "Der Text darf maximal %d MB groß sein",
	TextsFieldTextInvalidUTF8: "Der Text muss gültiges UTF-8 sein",
	TextsFieldTextInfo:        "Eingefügter Text und hochgeladene Dateien dürfen bis zu %d MB groß sein",
	TextsFieldTextWordsOver:   "Datei-Upload empfohlen",

	//API-Feldvalidierung
	TextsFieldNameType:              "Der Name muss eine Zeichenkette sein",
	TextsFieldNameInvalidUTF8:       "Der Name enthält ungültige UTF-8-Zeichen",
	TextsFieldFileNameRequired:      "Geben Sie einen Dateinamen ein",
	TextsFieldFilenameMinCodePoints: "Der Dateiname muss mindestens %d Zeichen lang sein",
	TextsFieldFilenameMaxBytes:      "Der Dateiname darf maximal %d Bytes lang sein",
	TextsFieldFilenamePattern:       "Der Dateiname darf nur Kleinbuchstaben, Ziffern und einfache Bindestriche enthalten",
	TextsFieldFilenameInvalid:       "Der Dateiname ist ungültig",
	TextsFieldFilenameType:          "Der Dateiname muss eine Zeichenkette sein",
	TextsFieldFilenameInvalidUTF8:   "Der Dateiname enthält ungültige UTF-8-Zeichen",
	TextsFieldFilesizeReadOnly:      "Die Dateigröße ergibt sich aus dem Text und kann nicht direkt geändert werden",
	TextsFieldFilehashReadOnly:      "Der Datei-Hash ergibt sich aus dem Text und kann nicht direkt geändert werden",

	//Sammlung
	TextsCollectionMetaDescription: "Textdateien für Autovervollständigung und Wortvorschläge hochladen und verwalten",
	TextsCollectionActionLabel:     "Text hinzufügen",

	//Erstellungsformular
	TextsCreateFormMetaDescription: "Textdatei hochladen oder Text eingeben für Autovervollständigung und Wortvorschläge",
	TextsCreateFormUnselected:      "Wählen Sie aus, wie Sie den Text bereitstellen möchten",
	TextsCreateFormActionLabel:     "Text hinzufügen",
	TextsCreateFormError:           "Ihr Text wurde möglicherweise nicht erstellt. Versuchen Sie es erneut oder",
	TextsCreateFormErrorLabelLink:  "prüfen Sie Ihre Texte",
	TextsCreateFormChoice:          "Wählen Sie eine Option",
	TextsCreateFormChoiceText:      "Text eingeben oder einfügen",
	TextsCreateFormChoiceFile:      "Datei hochladen",

	//Erstellen
	TextsCreateFlashSuccess: "Der Text wurde erstellt",
	TextsCreateError:        "Ihr Text wurde nicht erstellt. Versuchen Sie es erneut.",
	TextsCreateRenderError:  "Ihr Text wurde erstellt, aber die Seite konnte nicht angezeigt werden.",

	//Element
	TextsItemDescription:         "Text für Autovervollständigung und Nächstes-Wort-Vorschläge",
	TextsItemMetaDescription:     "%s. Text für Autovervollständigung und Nächstes-Wort-Vorschläge.",
	TextsItemDialogDeleteKeep:    "Text behalten",
	TextsItemSeeStatus:           "Status ansehen",
	TextsItemGetSuggestions:      "Vorschläge erhalten",
	TextsItemRefreshForWordcount: "Seite für Wortanzahl neu laden",
	TextsItemManage:              "Verwalten",

	//Datei
	TextsFileDescription: "Reiner Textinhalt eines Texts",

	//Status
	TextsStatusDescription:     "Verarbeitungsstatus eines Texts",
	TextsStatusMetaDescription: `Verarbeitungsstatus von Text „%s"`,
	TextsStatusPending:         "Verarbeitung ausstehend",
	TextsStatusProcessing:      "Wird verarbeitet",
	TextsStatusFailed:          "Verarbeitung fehlgeschlagen",
	TextsStatusComplete:        "Verarbeitung abgeschlossen",
	TextsStatusUnknown:         "Status unbekannt",
	TextsStatusView:            "Status ansehen",

	//Bearbeitungsformular
	TextsEditFormDescription:        "Name oder Inhalt eines Texts ändern",
	TextsEditFormMetaDescription:    `Name oder Inhalt von „%s" ändern`,
	TextsEditFormFileCurrent:        "Aktuelle Datei",
	TextsEditFormChoice:             "Möchten Sie den Text ersetzen?",
	TextsEditFormChoiceKeep:         "Bestehenden Text behalten",
	TextsEditFormChoiceText:         "Neuen Text eingeben oder einfügen",
	TextsEditFormChoiceFile:         "Neue Datei hochladen",
	TextsEditFormError:              "Ihr Text wurde möglicherweise nicht aktualisiert. Versuchen Sie es erneut oder",
	TextsEditFormErrorLabelLink:     "prüfen Sie den Text",
	TextsEditFormPrecondition:       "Ihre Änderungen wurden nicht gespeichert. Der Text wurde nach dem Öffnen dieser Seite geändert. Prüfen Sie vor dem Überschreiben die",
	TextsEditFormPreconditionAnchor: "aktuelle Version",
	TextsEditFormActionOverwrite:    "Text überschreiben",

	//Aktualisieren
	TextsUpdateFlashSuccess:         "Der Text wurde aktualisiert",
	TextsUpdateError:                "Ihr Text wurde nicht aktualisiert. Versuchen Sie es erneut.",
	TextsUpdateRenderError:          "Ihr Text wurde aktualisiert, aber die Seite konnte nicht angezeigt werden.",
	TextsUpdateNotFound:             "Ihre Änderungen wurden nicht gespeichert. Dieser Text existiert nicht mehr.",
	TextsUpdatePreconditionRequired: "Ihre Änderungen wurden nicht gespeichert. Die Anfrage muss das aktuelle ETag im If-Match-Header mitsenden.",
	TextsUpdatePreconditionFailed:   "Ihre Änderungen wurden nicht gespeichert. Das ETag des Texts und das ETag im If-Match-Header stimmen nicht überein.",

	//Löschformular
	TextsDeleteFormDescription:      "Dauerhaftes Löschen eines Texts und aller abgeleiteten Vorschläge bestätigen",
	TextsDeleteFormTitle:            `„%s" löschen?`,
	TextsDeleteFormMetaDescription:  `Dauerhaftes Löschen von „%s" und allen abgeleiteten Vorschlägen bestätigen`,
	TextsDeleteFormWarningPermanent: `"%s" und alle daraus abgeleiteten Vorschläge werden unwiderruflich gelöscht.`,
	TextsDeleteFormActionLabel:      "Text löschen",

	//Löschen
	TextsDeleteSuccess:              "Der Text wurde gelöscht",
	TextsDeletePreconditionFailed:   "Der Text wurde nicht gelöscht. Rufen Sie den aktuellen Zustand ab und versuchen Sie es mit dem aktuellen ETag im If-Match-Header erneut.",
	TextsDeletePreconditionRequired: "Der Text wurde nicht gelöscht. Die Anfrage muss das aktuelle ETag im If-Match-Header mitsenden.",
	TextsDeletePrecondition:         "Der Text wurde nicht gelöscht, da er nach dem Öffnen der Seite geändert wurde. Prüfen Sie die aktuelle Version, bevor Sie es erneut versuchen.",
	TextsDeleteNoPrecondition:       "Der Text wurde nicht gelöscht, da die Version nicht überprüft werden konnte. Prüfen Sie die aktuellen Details, bevor Sie es erneut versuchen.",

	//---
	//Verarbeitungsschritte
	ProcessingReadingText:          "Text wird gelesen",
	ProcessingCounting:             "Wörter und Wortfolgen werden gezählt",
	ProcessingPreparingSuggestions: "Vorschläge werden vorbereitet",
	ProcessingSavingSuggestions:    "Vorschläge werden gespeichert",

	//---
	//Vorschläge
	SuggestionsTitleFilteredTextID:            `Vorschläge für "%s"`,
	SuggestionsAction:                         "Vorschläge abrufen",
	SuggestionsError:                          "Vorschläge konnten nicht geladen werden",
	SuggestionsFilterTextError:                "Filtern nach dem ausgewählten Text nicht möglich",
	SuggestionsFilterTextNotFound:             "Der ausgewählte Text wurde nicht gefunden",
	SuggestionsFilterSourceInvalid:            "Muss ein gültiger Pfad zu einer Text-Ressource sein",
	SuggestionsFilterTextProcessingFailed:     "Die Verarbeitung des ausgewählten Texts ist fehlgeschlagen",
	SuggestionsFilterTextProcessingIncomplete: "Die Verarbeitung des ausgewählten Texts ist noch nicht abgeschlossen",
	SuggestionsBackToLast:                     "Zurück zu den letzten Vorschlägen",
	SuggestionsNoTexts:                        "Fügen Sie zuerst einen Text hinzu, um Vorschläge zu erhalten",
	SuggestionsLimitError:                     "Ungültiges Vorschlagslimit",
	SuggestionsLimitWrongType:                 "Muss eine ganze Zahl sein",
	SuggestionsLimitMinimum:                   "Muss mindestens %d sein (erhalten: %d)",
	SuggestionsLimitMaximum:                   "Darf höchstens %d sein (erhalten: %d)",

	//---
	//Startseite
	HomeSubtitle:                 "Texte hochladen für Autovervollständigung und Nächstes-Wort-Vorschläge",
	HomeMetaDescription:          "Textkorpora hochladen und N-Gramm-basierte Autovervollständigung sowie Wortvorschläge abrufen",
	HomeNavHeading:               "Bereiche",
	HomeTextsDescription:         "Texte hochladen, einsehen und verwalten",
	HomeSuggestionsDescription:   "Autovervollständigung und Nächstes-Wort-Vorschläge abrufen",
	HomeDocumentationDescription: "API-Spezifikationen und Dokumentation",

	//---
	//Dokumentation
	DocsFiles:                         "Dateien",
	DocsRelsCollectionMetaDescription: "Vom Dienst verwendete benutzerdefinierte Link-Relationen",
	DocsRelsDeleteFormBodyDescription: "Die Zielressource stellt ein Formular zum dauerhaften Löschen der Kontextressource bereit.",
	DocsRelsDeleteFormMetaDescription: "Definiert den erweiterten Link-Relationstyp delete-form",

	//Problemtypen
	DocsProblemGenericDescription:           "Fehler ohne weitere Semantik über den HTTP-Statuscode hinaus, ergänzt um eine lokalisierte Detailmeldung für diesen Fall.",
	DocsProblemValidationDescription:        "Die Anfrage hat die Validierung nicht bestanden. Details zu den einzelnen Feldern finden Sie unter errors.",
	DocsProblemTitleDescription:             "Kurze Zusammenfassung des Problemtyps. Inhaltlich stets identisch, lediglich lokalisiert.",
	DocsProblemsFieldErrorsTitle:            "Feld-Fehler",
	DocsProblemsFieldErrorsDescription:      "Liste aller fehlerhaften Felder mit stabilem Fehlercode, Parametern, Feldname und lokalisierter Begründung.",
	DocsProblemsFieldErrorNameTitle:         "Name",
	DocsProblemsFieldErrorNameDescription:   "Name des fehlerhaften Felds oder Parameters",
	DocsProblemsFieldErrorCodeTitle:         "Code",
	DocsProblemsFieldErrorCodeDescription:   "Stabiler maschinenlesbarer Code der verletzten Bedingung",
	DocsProblemsFieldErrorParamsTitle:       "Parameter",
	DocsProblemsFieldErrorParamsDescription: "Zusätzliche Parameter zur Spezifikation der Bedingung, etwa Grenzwerte oder erwartete Typen",
	DocsProblemsFieldErrorReasonTitle:       "Grund",
	DocsProblemsFieldErrorReasonDescription: "Menschenlesbare, lokalisierte Fehlermeldung",

	//Einschränkungen
	DocsConstraintsNotBlank:               "nicht leer",
	DocsConstraintsMinCodePoints:          "min. %d Codepoints",
	DocsConstraintsMaxCodePoints:          "max. %d Codepoints",
	DocsConstraintsPattern:                "Muster: %s",
	DocsConstraintsMinimum:                "min. %d",
	DocsConstraintsMaximum:                "max. %d",
	DocsConstraintsMinBytes:               "min. %s",
	DocsConstraintsMaxBytes:               "max. %s",
	DocsConstraintsMinWords:               "min. %s Wörter",
	DocsConstraintsMaxWords:               "max. %s Wörter",
	DocsConstraintsEncoding:               "Kodierung: %s",
	DocsConstraintsSafeFilename:           "sicherer Dateiname",
	DocsConstraintsSha256Hex:              "SHA-256-Hex",
	DocsConstraintsFormat:                 "Format: %s",
	DocsConstraintsDefault:                "Standard: %s",
	DocsDocLinkrelsTitle:                  "Link-Relationen",
	DocsDocLinkrelsCaption:                "Link-Relationen im Kontext von %s",
	DocsDocLinkrelsHeadRelation:           "Relation",
	DocsDocLinkrelsHeadTitle:              "Titel",
	DocsDocLinkrelsHeadDescription:        "Beschreibung",
	DocsDocResponseTypesTitle:             "Antworttypen",
	DocsDocResponseTypesCaption:           "Unterstützte Antworttypen für Ressource %s",
	DocsDocResponseTypesHeadType:          "Medientyp",
	DocsDocResponseTypesHeadLabel:         "Bezeichnung",
	DocsDocResponseTypesHeadExtension:     "Dateiendung",
	DocsDocResponseTypesHeadUsage:         "Verwendung",
	DocsDocResponseTypesHeadNotes:         "Hinweise",
	DocsDocResponseTypesHeadReference:     "Referenz",
	DocsDocResponseTypesLinkset:           "Links aus HTTP-Link und Ankern der HTML-Antwort",
	DocsDocResponseTypesLinksetJSON:       "Links aus HTTP-Link und Ankern der HTML-Antwort im JSON-Linkset-Format",
	DocsServiceDocDescription:             "Menschenlesbare Dokumentation der Anwendung",
	DocsServiceDescDescription:            "Maschinenlesbare Beschreibung der API",
	DocsDocDescription:                    "Menschenlesbare Dokumentation dieser Ressource",
	DocsDescDescription:                   "Maschinenlesbare OpenAPI-Spezifikation dieser Ressource",
	DocsDocHomeDescription:                "Basis-URL, Einstiegspunkt und Startseite des Dienstes",
	DocsDocHomeHTML:                       "Enthält eine kurze Beschreibung der Anwendung sowie Links zur Textsammlung, zur Vorschlagsseite und zur Dienstdokumentation",
	DocsDocHomeRelTextsCollection:         "Sammlung von Texten für die Vorschläge sowie Link zum Erstellungsformular",
	DocsDocHomeRelSuggestions:             "Seite zum Schreiben von Text mit passenden Nächstes-Wort- und Autovervollständigungsvorschlägen",
	DocsDocTextsCollectionDescription:     "Abrufbare Repräsentationen enthalten eine Liste von Links zu allen vorhandenen Texten. Die HTML-Repräsentation enthält zusätzlich einen Link zum Erstellungsformular. Mit POST auf die Textsammlung kann ein neuer Text erstellt werden.",
	DocsDocTextsCollectionPostDescription: "Erstellt einen neuen Text und reiht ihn zur Hintergrundverarbeitung ein.",
	DocsDocTextsCollectionHTML:            "Enthält einen Link zum Erstellungsformular und eine Liste von Links zu den einzelnen Texten",
	DocsDocTextsCollectionRelItem:         "Einzelner Text in der Sammlung",
	DocsDocTextsCreateFormRel:             "HTML-Formular zum Hochladen oder Einfügen eines neuen Texts",
	DocsDocTextsCreateFormRelCollection:   "Zurück zur Textsammlung",
	DocsDocTextsItemRelCollection:         "Sammlung aller Texte",
	DocsDocTextsItemRelEnclosure:          "Roher Klartextinhalt dieses Texts",
	DocsDocTextsItemRelStatus:             "Verarbeitungsstatus und Live-Fortschritt dieses Texts",
	DocsDocTextsItemRelEditForm:           "HTML-Formular zum Bearbeiten dieses Texts",
	DocsDocTextsItemRelDeleteForm:         "HTML-Bestätigungsformular zum Löschen dieses Texts",
	DocsDocTextsItemRelSearch:             "Autovervollständigungsvorschläge gefiltert auf diesen Text",
	DocsDocTextsEditFormRelItem:           "Zu bearbeitender Text",
	DocsDocTextsDeleteFormRelItem:         "Zu löschender Text",
	DocsDocTextsEnclosureRelItem:          "Übergeordneter Text dieser Datei",
	DocsDocTextsStatusRelItem:             "Text, dessen Status gemeldet wird",
	DocsDocMethods:                        "Erlaubte Methoden",
	DocsDocPathParamsTitle:                "Pfadparameter",
	DocsDocQueryParamsTitle:               "Abfrageparameter",
	DocsQuerySuggestionsText:              "Eingabetext; ein unvollständiges Wort am Ende liefert Autovervollständigung, ein Leerzeichen am Ende liefert Vorschläge für das nächste Wort",
	DocsQuerySuggestionsSource:            "Vorschläge anhand des Ressourcenpfads auf einen einzelnen fertig verarbeiteten Text beschränken",
	DocsQuerySuggestionsLimit:             "Maximale Anzahl zurückgegebener Vorschläge",
	DocsQuerySuggestionsNext:              "Nur für HTML: leitet auf die kanonische Textabfrage mit dem gewählten Vorschlag weiter",
	DocsQueryTextsFileDownload:            "Wenn vorhanden, wird Content-Disposition: attachment statt inline gesendet",
	DocsQueryTextsCreateFormText:          "Füllt das Textfeld des HTML-Erstellungsformulars vorab aus",
	DocsSuggestionsConflictDescription:    "Der ausgewählte Text ist noch nicht für Vorschläge bereit (ausstehend, in Verarbeitung oder fehlgeschlagen)",
	DocsDocOperationsTitle:                "Operationen",
	DocsDocCacheControl:                   "Cache-Control",
	DocsDocSchema:                         "Schema",
	DocsDocMaxSize:                        "Maximale Größe",
	DocsDocPreferences:                    "Präferenzen",
	DocsDocRedirect:                       "Weiterleitung",
	DocsDocFieldsHeadName:                 "Feld",
	DocsDocFieldsHeadRequired:             "Erforderlich",
	DocsDocFieldsHeadType:                 "Typ",
	DocsDocFieldsHeadConstraints:          "Einschränkungen",
	DocsDocFieldsHeadDescription:          "Beschreibung",
}
