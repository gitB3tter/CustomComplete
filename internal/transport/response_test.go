package transport

import (
	"customcomplete/internal/cache"
	"customcomplete/internal/errs"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/routes"
	"customcomplete/internal/weblinking"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/text/language"
)

func TestProblem(t *testing.T) {
	lang := language.English
	summaryTitle := i18n.Translate(lang, i18n.CommonErrorSummaryTitle)
	serviceTitle := i18n.Translate(lang, i18n.CommonErrorService)
	fields := errs.Fields{errs.FieldFromCoded("name", errs.Required(), "name is required")}

	t.Run("ProblemGeneric JSON and schema", func(t *testing.T) {
		p := ProblemGeneric("bad payload")
		if p.SchemaPath() != ProblemGenericPath {
			t.Fatalf("SchemaPath() = %s, want %s", p.SchemaPath(), ProblemGenericPath)
		}
		gotLink := p.DescribedBy(lang)
		wantLink := weblinking.New(weblinking.DescribedBy, ProblemGenericPath.URL()).
			WithTitle(i18n.Translate(lang, i18n.NavigationDocsSchemas)).
			WithType(mediatypes.SchemaJSON)
		if gotLink.String() != wantLink.String() {
			t.Errorf("DescribedBy() = %q, want %q", gotLink.String(), wantLink.String())
		}

		b, err := json.Marshal(p)
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		if string(b) != `{"detail":"bad payload"}` {
			t.Errorf("json.Marshal(ProblemGeneric) = %s, want {\"detail\":\"bad payload\"}", b)
		}
	})

	t.Run("ProblemFieldError JSON and schema", func(t *testing.T) {
		p := ProblemFieldError(lang, fields, "validation failed")
		if p.SchemaPath() != ProblemErrorsPath {
			t.Fatalf("SchemaPath() = %s, want %s", p.SchemaPath(), ProblemErrorsPath)
		}
		if got, want := p.DescribedBy(lang).String(), weblinking.New(weblinking.DescribedBy, ProblemErrorsPath.URL()).
			WithTitle(i18n.Translate(lang, i18n.NavigationDocsSchemas)).
			WithType(mediatypes.SchemaJSON).String(); got != want {
			t.Errorf("DescribedBy() = %q, want %q", got, want)
		}

		b, err := json.Marshal(p)
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(b, &decoded); err != nil {
			t.Fatalf("json.Unmarshal: %v", err)
		}
		if decoded["type"] != ProblemErrorsPath.String() {
			t.Errorf("type = %v, want %s", decoded["type"], ProblemErrorsPath)
		}
		if decoded["title"] != summaryTitle {
			t.Errorf("title = %v, want %q", decoded["title"], summaryTitle)
		}
		if decoded["detail"] != "validation failed" {
			t.Errorf("detail = %v, want %q", decoded["detail"], "validation failed")
		}
		if errsVal, ok := decoded["errors"].([]any); !ok || len(errsVal) != 1 {
			t.Errorf("errors = %#v, want 1 item", decoded["errors"])
		}
	})

	t.Run("String and PlainText", func(t *testing.T) {
		tests := []struct {
			name      string
			problem   Problem
			status    int
			wantStr   string
			wantPlain string
		}{
			{
				name:      "4xx generic with detail",
				problem:   ProblemGeneric("invalid input"),
				status:    http.StatusBadRequest,
				wantStr:   "invalid input",
				wantPlain: summaryTitle + "\ninvalid input",
			},
			{
				name:      "5xx generic with detail",
				problem:   ProblemGeneric("try again"),
				status:    http.StatusInternalServerError,
				wantStr:   "try again",
				wantPlain: serviceTitle + "\ntry again",
			},
			{
				name:      "4xx generic empty",
				problem:   ProblemGeneric(""),
				status:    http.StatusBadRequest,
				wantStr:   "",
				wantPlain: summaryTitle,
			},
			{
				name:      "5xx generic empty",
				problem:   ProblemGeneric(""),
				status:    http.StatusInternalServerError,
				wantStr:   "",
				wantPlain: serviceTitle,
			},
			{
				name:      "field errors empty detail",
				problem:   ProblemFieldError(lang, fields, ""),
				status:    http.StatusUnprocessableEntity,
				wantStr:   summaryTitle + "\n" + fields.String(),
				wantPlain: summaryTitle + "\n" + fields.String(),
			},
			{
				name:      "field errors with detail",
				problem:   ProblemFieldError(lang, fields, "check fields"),
				status:    http.StatusUnprocessableEntity,
				wantStr:   summaryTitle + "\ncheck fields\n" + fields.String(),
				wantPlain: summaryTitle + "\ncheck fields\n" + fields.String(),
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				if got := tc.problem.String(); got != tc.wantStr {
					t.Errorf("String() = %q, want %q", got, tc.wantStr)
				}
				if got := tc.problem.PlainText(tc.status, lang); got != tc.wantPlain {
					t.Errorf("PlainText(%d) = %q, want %q", tc.status, got, tc.wantPlain)
				}
			})
		}
	})
}

func TestWriteError(t *testing.T) {
	lang := language.English
	upLink := weblinking.New(weblinking.Up, routes.RootPath.URL()).WithTitle("Home")
	backLink := weblinking.New(weblinking.Up, routes.SuggestionsPath.URL()).WithTitle("Back")
	fields := errs.Fields{errs.FieldFromCoded("limit", errs.Minimum(1, 0), "too small")}

	newReq := func(accept string) *http.Request {
		req := httptest.NewRequest(http.MethodPost, "/items", nil)
		req = req.WithContext(i18n.WithLangTag(req.Context(), lang))
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		return req
	}

	assertErrorHeaders := func(t *testing.T, h http.Header) {
		t.Helper()
		if got := h.Get("Cache-Control"); got != cache.NoStore.String() {
			t.Errorf("Cache-Control = %q, want %q", got, cache.NoStore.String())
		}
		vary := h.Get("Vary")
		if !strings.Contains(vary, "Accept") || !strings.Contains(vary, "Accept-Language") {
			t.Errorf("Vary = %q, want Accept and Accept-Language", vary)
		}
	}

	t.Run("negotiates HTML, ProblemJSON, JSON, and TextPlain with links and describedby", func(t *testing.T) {
		tests := []struct {
			name         string
			accept       string
			problem      Problem
			status       int
			links        weblinking.Links
			wantType     mediatypes.Type
			wantBody     string
			wantLink     string
			wantSchemaIn bool
		}{
			{
				name:     "HTML omits describedby and keeps non-zero links",
				accept:   mediatypes.HTML.String(),
				problem:  ProblemGeneric("bad"),
				status:   http.StatusBadRequest,
				links:    weblinking.Links{weblinking.Link{}, upLink},
				wantType: mediatypes.HTML,
				wantBody: "<p>bad</p>",
				wantLink: upLink.String(),
			},
			{
				name:         "ProblemJSON appends ProblemGeneric describedby",
				accept:       mediatypes.ProblemJSON.String(),
				problem:      ProblemGeneric("bad"),
				status:       http.StatusBadRequest,
				links:        weblinking.Links{upLink},
				wantType:     mediatypes.ProblemJSON,
				wantBody:     `{"detail":"bad"}`,
				wantLink:     weblinking.Links{upLink, ProblemGeneric("bad").DescribedBy(lang)}.String(),
				wantSchemaIn: true,
			},
			{
				name:         "JSON appends ProblemErrors describedby and keeps multiple links",
				accept:       mediatypes.JSON.String(),
				problem:      ProblemFieldError(lang, fields, ""),
				status:       http.StatusUnprocessableEntity,
				links:        weblinking.Links{backLink, upLink},
				wantType:     mediatypes.JSON,
				wantLink:     weblinking.Links{backLink, upLink, ProblemFieldError(lang, fields, "").DescribedBy(lang)}.String(),
				wantSchemaIn: true,
			},
			{
				name:     "TextPlain omits describedby and deletes stale Link when empty",
				accept:   mediatypes.TextPlain.String(),
				problem:  ProblemGeneric("bad"),
				status:   http.StatusBadRequest,
				links:    weblinking.Links{weblinking.Link{}},
				wantType: mediatypes.TextPlain,
				wantBody: ProblemGeneric("bad").PlainText(http.StatusBadRequest, lang),
				wantLink: "",
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				rec := httptest.NewRecorder()
				rec.Header().Set("Link", "</stale>; rel=\"self\"")

				WriteError(rec, newReq(tc.accept), tc.status, tc.problem, tc.links, func(language.Tag) ([]byte, error) {
					return []byte("<p>bad</p>"), nil
				})

				if rec.Code != tc.status {
					t.Fatalf("status = %d, want %d", rec.Code, tc.status)
				}
				assertErrorHeaders(t, rec.Header())
				if got := rec.Header().Get("Content-Type"); got != tc.wantType.String() {
					t.Errorf("Content-Type = %q, want %q", got, tc.wantType.String())
				}
				if got := rec.Header().Get("Link"); got != tc.wantLink {
					t.Errorf("Link = %q, want %q", got, tc.wantLink)
				}
				if tc.wantSchemaIn && !strings.Contains(rec.Header().Get("Link"), `type="application/schema+json"`) {
					t.Errorf("Link %q missing schema media type", rec.Header().Get("Link"))
				}
				if tc.wantBody != "" && rec.Body.String() != tc.wantBody {
					t.Errorf("body = %q, want %q", rec.Body.String(), tc.wantBody)
				}
			})
		}
	})

	t.Run("failing htmlFn falls back to plain text without Link header", func(t *testing.T) {
		rec := httptest.NewRecorder()
		rec.Header().Set("Link", "</stale>; rel=\"self\"")
		p := ProblemFieldError(lang, fields, "")

		WriteError(rec, newReq(mediatypes.HTML.String()), http.StatusUnprocessableEntity, p, weblinking.Links{upLink}, func(language.Tag) ([]byte, error) {
			return nil, errors.New("template failure")
		})

		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
		}
		assertErrorHeaders(t, rec.Header())
		if got := rec.Header().Get("Link"); got != "" {
			t.Errorf("Link = %q, want empty on render fallback", got)
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
			t.Errorf("Content-Type = %q, want text/plain*", got)
		}
		wantBody := p.PlainText(http.StatusUnprocessableEntity, lang) + "\n"
		if rec.Body.String() != wantBody {
			t.Errorf("body = %q, want %q", rec.Body.String(), wantBody)
		}
	})

	t.Run("UnsupportedMediatype preserves Accept-Post/Accept-Patch and emits describedby", func(t *testing.T) {
		for _, tc := range []struct {
			method     string
			headerName string
		}{
			{method: http.MethodPost, headerName: "Accept-Post"},
			{method: http.MethodPatch, headerName: "Accept-Patch"},
		} {
			t.Run(tc.method, func(t *testing.T) {
				req := httptest.NewRequest(tc.method, "/texts", nil)
				req = req.WithContext(i18n.WithLangTag(req.Context(), lang))
				req.Header.Set("Accept", mediatypes.ProblemJSON.String())
				rec := httptest.NewRecorder()

				UnsupportedMediatype(rec, req, upLink, mediatypes.TextPlain, mediatypes.Types{mediatypes.JSON})

				if rec.Code != http.StatusUnsupportedMediaType {
					t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnsupportedMediaType)
				}
				if got := rec.Header().Get(tc.headerName); got != mediatypes.JSON.String() {
					t.Errorf("%s = %q, want %q", tc.headerName, got, mediatypes.JSON.String())
				}
				wantLink := weblinking.Links{upLink, ProblemGeneric("").DescribedBy(lang)}.String()
				if got := rec.Header().Get("Link"); got != wantLink {
					t.Errorf("Link = %q, want %q", got, wantLink)
				}
			})
		}
	})

	t.Run("InternalError separates heading from detail and emits describedby", func(t *testing.T) {
		tryAgain := i18n.Translate(lang, i18n.HTTPErrorInternalServerErrorTryAgain)
		service := i18n.Translate(lang, i18n.CommonErrorService)

		t.Run("ProblemJSON", func(t *testing.T) {
			rec := httptest.NewRecorder()
			InternalError(rec, newReq(mediatypes.ProblemJSON.String()), errors.New("boom"), upLink)

			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
			}
			var decoded Problem
			if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
				t.Fatalf("json.Unmarshal: %v", err)
			}
			wantDetail := service + ". " + tryAgain
			if decoded.Detail != wantDetail {
				t.Errorf("detail = %q, want %q", decoded.Detail, wantDetail)
			}
			wantLink := weblinking.Links{upLink, ProblemGeneric("").DescribedBy(lang)}.String()
			if got := rec.Header().Get("Link"); got != wantLink {
				t.Errorf("Link = %q, want %q", got, wantLink)
			}
		})

		t.Run("TextPlain", func(t *testing.T) {
			rec := httptest.NewRecorder()
			InternalError(rec, newReq(mediatypes.TextPlain.String()), errors.New("boom"), upLink)

			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
			}
			want := service + ". " + tryAgain
			if rec.Body.String() != want {
				t.Errorf("body = %q, want %q", rec.Body.String(), want)
			}
			if strings.Count(rec.Body.String(), service) != 1 {
				t.Errorf("body repeated service heading: %q", rec.Body.String())
			}
		})
	})
}
