package texts

import (
	"bytes"
	"customcomplete/internal/errs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"

	"github.com/gitB3tter/httpkit/weblinking"

	"golang.org/x/text/language"
)

func TestUpdateSchemaOmitsSourceAndExcludesBothTextAndFile(t *testing.T) {
	root := updateSchema(language.English)

	if _, ok := root.Properties[sourceField]; ok {
		t.Errorf("updateSchema unexpectedly includes %q property", sourceField)
	}
	if root.AdditionalProperties == nil || !*root.AdditionalProperties {
		t.Errorf("updateSchema AdditionalProperties = %v, want true", root.AdditionalProperties)
	}
	if root.Not == nil || !slices.Equal(root.Not.Required, []string{textField, fileField}) {
		t.Errorf("updateSchema Not = %#v, want Required [%q %q]", root.Not, textField, fileField)
	}
}

func newMultipartRequest(t *testing.T, fields map[string]string, fileName, fileContents string) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatalf("WriteField(%q): %v", k, err)
		}
	}
	if fileName != "" {
		fw, err := mw.CreateFormFile(fileField, fileName)
		if err != nil {
			t.Fatalf("CreateFormFile: %v", err)
		}
		if _, err := fw.Write([]byte(fileContents)); err != nil {
			t.Fatalf("fw.Write: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("mw.Close: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/texts/1", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func TestParseMultipartFormDefaultKeepAndSourceErrors(t *testing.T) {
	escape := weblinking.New(weblinking.Up, url.URL{Path: "/texts"})

	t.Run("update defaults omitted source and text/file to keep", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := newMultipartRequest(t, map[string]string{nameField: "Hamlet"}, "", "")

		userData, _, _, errSource, proceed := parseMultipartFormOrRespond(rec, req, language.English, escape, validSources)
		if !proceed || errSource != nil {
			t.Fatalf("got proceed=%v errSource=%v, want proceed=true nil", proceed, errSource)
		}
		if userData.Source != keep {
			t.Errorf("userData.Source = %q, want %q", userData.Source, keep)
		}
	})

	t.Run("update returns errSource when both text and file are sent without source", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := newMultipartRequest(t, map[string]string{
			nameField: "Hamlet",
			textField: "hello world",
		}, "sample.txt", "hello world")

		_, _, _, errSource, proceed := parseMultipartFormOrRespond(rec, req, language.English, escape, validSources)
		if !proceed || !errs.HasCode(errSource, errs.CodeEnum) {
			t.Fatalf("got proceed=%v errSource=%v, want proceed=true CodeEnum", proceed, errSource)
		}
	})

	t.Run("create does not default to keep when text and file are omitted", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := newMultipartRequest(t, map[string]string{nameField: "Hamlet"}, "", "")

		userData, _, _, errSource, proceed := parseMultipartFormOrRespond(rec, req, language.English, escape, sources{text, file})
		if !proceed || errSource != nil {
			t.Fatalf("got proceed=%v errSource=%v, want proceed=true nil", proceed, errSource)
		}
		if userData.Source != "" {
			t.Errorf("userData.Source = %q, want empty", userData.Source)
		}
	})

	t.Run("update returns CodeEnum when source is explicitly invalid", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := newMultipartRequest(t, map[string]string{
			nameField:   "Hamlet",
			sourceField: "bogus",
		}, "", "")

		_, _, _, errSource, proceed := parseMultipartFormOrRespond(rec, req, language.English, escape, validSources)
		if !proceed || !errs.HasCode(errSource, errs.CodeEnum) {
			t.Fatalf("got proceed=%v errSource=%v, want proceed=true CodeEnum", proceed, errSource)
		}
	})

	t.Run("explicit invalid source with text returns CodeEnum instead of inferring text", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := newMultipartRequest(t, map[string]string{
			nameField:   "Hamlet",
			sourceField: "bogus",
			textField:   "hello world",
		}, "", "")

		_, _, _, errSource, proceed := parseMultipartFormOrRespond(rec, req, language.English, escape, validSources)
		if !proceed || !errs.HasCode(errSource, errs.CodeEnum) {
			t.Fatalf("got proceed=%v errSource=%v, want proceed=true CodeEnum", proceed, errSource)
		}
	})

	t.Run("create rejects source=keep even when text is provided", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := newMultipartRequest(t, map[string]string{
			nameField:   "Hamlet",
			sourceField: string(keep),
			textField:   "hello world",
		}, "", "")

		_, _, _, errSource, proceed := parseMultipartFormOrRespond(rec, req, language.English, escape, sources{text, file})
		if !proceed || !errs.HasCode(errSource, errs.CodeEnum) {
			t.Fatalf("got proceed=%v errSource=%v, want proceed=true CodeEnum", proceed, errSource)
		}
	})

	t.Run("omitted source with empty text and no file part infers text", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := newMultipartRequest(t, map[string]string{
			nameField: "Hamlet",
			textField: "",
		}, "", "")

		userData, _, _, errSource, proceed := parseMultipartFormOrRespond(rec, req, language.English, escape, validSources)
		if !proceed || errSource != nil {
			t.Fatalf("got proceed=%v errSource=%v, want proceed=true nil", proceed, errSource)
		}
		if userData.Source != text {
			t.Errorf("userData.Source = %q, want %q", userData.Source, text)
		}
	})

	t.Run("omitted source with empty text and empty file part (no-JS blank form) leaves source empty", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := newMultipartRequest(t, map[string]string{
			nameField: "Hamlet",
			textField: "",
			fileField: "",
		}, "", "")

		userData, _, _, errSource, proceed := parseMultipartFormOrRespond(rec, req, language.English, escape, validSources)
		if !proceed || errSource != nil {
			t.Fatalf("got proceed=%v errSource=%v, want proceed=true nil", proceed, errSource)
		}
		if userData.Source != "" {
			t.Errorf("userData.Source = %q, want empty", userData.Source)
		}
	})
}
