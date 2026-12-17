package transport

import (
	"customcomplete/internal/i18n"
	"customcomplete/internal/meta"
	"customcomplete/internal/schema"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

func TestStatusText(t *testing.T) {
	mappedCodes := []int{
		http.StatusSeeOther,
		http.StatusNotModified,
		http.StatusNotFound,
		http.StatusNotAcceptable,
		http.StatusPreconditionFailed,
		http.StatusRequestEntityTooLarge,
		http.StatusUnsupportedMediaType,
		http.StatusPreconditionRequired,
		http.StatusInternalServerError,
	}

	for _, code := range mappedCodes {
		en := StatusText(language.English, code)
		de := StatusText(language.German, code)
		if en == "" {
			t.Errorf("StatusText(en, %d) returned empty string", code)
		}
		if de == "" {
			t.Errorf("StatusText(de, %d) returned empty string", code)
		}
		if en == de {
			t.Errorf("StatusText(en, %d) == StatusText(de, %d) == %q, want localized texts", code, code, en)
		}
	}

	if got := StatusText(language.English, http.StatusOK); got != http.StatusText(http.StatusOK) {
		t.Errorf("StatusText(en, 200) = %q, want %q", got, http.StatusText(http.StatusOK))
	}
	if got := StatusText(language.German, 999); got != "" {
		t.Errorf("StatusText(de, 999) = %q, want empty", got)
	}
}

func TestProblemGenericSchema(t *testing.T) {
	en := ProblemGenericSchema(language.English)
	de := ProblemGenericSchema(language.German)

	if en.Title == "" || de.Title == "" {
		t.Fatalf("ProblemGenericSchema Title empty: en=%q de=%q", en.Title, de.Title)
	}
	if en.Title == de.Title {
		t.Errorf("ProblemGenericSchema Title not localized: en=%q de=%q", en.Title, de.Title)
	}
	if en.Description == "" || de.Description == "" {
		t.Fatalf("ProblemGenericSchema Description empty: en=%q de=%q", en.Description, de.Description)
	}
	if en.Description == de.Description {
		t.Errorf("ProblemGenericSchema Description not localized: en=%q de=%q", en.Description, de.Description)
	}
}

func TestNegotiateGet(t *testing.T) {
	parentPat := routepath.MustPath("/items")
	itemTmpl := routepath.MustTemplate("/items/{id}")
	constText := func(s string) i18n.TranslateFuncNoArgs {
		return func(language.Tag) string { return s }
	}
	parentRes, err := meta.NewResource(parentPat, nil, constText("Items"), constText("Items desc"), meta.Get{
		Responses: meta.Responses{{Type: mediatype.HTML}},
	}, nil, meta.ResourceConfig{DocPath: routepath.MustPath("/docs/items")})
	if err != nil {
		t.Fatalf("NewResource(parent): %v", err)
	}
	itemRes, err := meta.NewResource(
		itemTmpl,
		map[routepath.Param]schema.Schema{routepath.MustParam("id"): schema.New(schema.String)},
		constText("Item"),
		constText("Item desc"),
		meta.Get{Responses: meta.Responses{{Type: mediatype.HTML}, {Type: mediatype.JSON}}},
		meta.Links{meta.NewMetaLink(weblinking.Up, parentPat, constText("Items"))},
		meta.ResourceConfig{DocPath: routepath.MustPath("/docs/items/item")},
	)
	if err != nil {
		t.Fatalf("NewResource(item): %v", err)
	}
	m := meta.NewMeta(meta.Config{}, meta.Resources{parentPat: parentRes, itemTmpl: itemRes})

	t.Run("negotiates language and media type with parent escape", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/items/1", nil)
		req = req.WithContext(i18n.WithLangTag(req.Context(), language.German))
		req.Header.Set("Accept", mediatype.JSON.String())
		rec := httptest.NewRecorder()

		langTag, respType, escape, ok := NegotiateMeta(rec, req, m, itemTmpl)
		if !ok || langTag != language.German || respType != mediatype.JSON || escape.Target() != "/items" {
			t.Fatalf("NegotiateGet = (%v, %v, %+v, %v), want (de, application/json, /items, true)", langTag, respType, escape, ok)
		}
	})

	t.Run("writes 406 on unacceptable Accept", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/items/1", nil)
		req = req.WithContext(i18n.WithLangTag(req.Context(), language.English))
		req.Header.Set("Accept", "application/xml")
		rec := httptest.NewRecorder()

		_, _, _, ok := NegotiateMeta(rec, req, m, itemTmpl)
		if ok || rec.Code != http.StatusNotAcceptable {
			t.Fatalf("NegotiateGet = (ok=%v, status=%d), want (false, 406)", ok, rec.Code)
		}
	})
}
