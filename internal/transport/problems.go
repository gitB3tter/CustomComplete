package transport

import (
	"customcomplete/internal/errs"
	"customcomplete/internal/i18n"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"net/http"
	"strings"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

// RFC 9457 Problem Details (+ optional field-errors extension)
type Problem struct {
	Type   routepath.Path `json:"type,omitzero"`
	Title  string         `json:"title,omitempty"`
	Detail string         `json:"detail,omitempty"`
	Errors errs.Fields    `json:"errors,omitempty"`
}

var (
	ProblemErrorsPath  routepath.Path = routes.DocsPath.MustJoin("problems", "errors")
	ProblemGenericPath routepath.Path = routes.DocsPath.MustJoin("problems", "generic")
)

func ProblemsErrorsSchema(langTag language.Tag) schema.Root {
	T := i18n.Func(langTag)

	required := map[string]schema.Schema{
		"type": schema.New(schema.String).
			WithConst(ProblemErrorsPath),
		"title": schema.New(schema.String).
			WithDescription(T(i18n.DocsProblemTitleDescription)),
		"errors": schema.New(schema.Array).
			WithItemsRef(errs.SchemaPath).
			WithMeta(T(i18n.DocsProblemsFieldErrorsTitle), T(i18n.DocsProblemsFieldErrorsDescription)),
	}

	return schema.NewRoot(
		ProblemErrorsPath,
		required,
	).WithOptional(map[string]schema.Schema{
		"detail": schema.New(schema.String),
	}).WithMeta(T(i18n.NavigationDocsProblemsErrors), T(i18n.DocsProblemValidationDescription))
}

func ProblemGenericSchema(langTag language.Tag) schema.Root {

	required := map[string]schema.Schema{
		"detail": schema.New(schema.String),
	}

	return schema.NewRoot(
		ProblemGenericPath,
		required,
	).WithMeta(
		i18n.Translate(langTag, i18n.NavigationDocsProblemsGeneric),
		i18n.Translate(langTag, i18n.DocsProblemGenericDescription),
	)
}

// ProblemGeneric constructs a generic RFC 9457 Problem Details value.
func ProblemGeneric(detail string) Problem {
	return Problem{
		Detail: detail,
	}
}

// ProblemFieldError constructs a validation/conflict Problem Details value for field errors.
func ProblemFieldError(langTag language.Tag, errsField errs.Fields, detail string) Problem {
	return Problem{
		Type:   ProblemErrorsPath,
		Title:  i18n.Translate(langTag, i18n.CommonErrorSummaryTitle),
		Detail: detail,
		Errors: errsField,
	}
}

// SchemaPath returns the JSON Schema path describing p.
func (p Problem) SchemaPath() routepath.Path {
	if !p.Type.IsZero() {
		return p.Type
	}
	return ProblemGenericPath
}

// DescribedBy returns the RFC 8288 describedby link for p's JSON Schema.
func (p Problem) DescribedBy(langTag language.Tag) weblinking.Link {
	return weblinking.New(weblinking.DescribedBy, p.SchemaPath().URL()).
		WithTitle(i18n.Translate(langTag, i18n.NavigationDocsSchemas)).
		WithType(mediatype.SchemaJSON)
}

// String formats the non-empty problem fields as newline-separated text.
func (p Problem) String() string {
	var parts []string
	if p.Title != "" {
		parts = append(parts, p.Title)
	}
	if p.Detail != "" {
		parts = append(parts, p.Detail)
	}
	if len(p.Errors) > 0 {
		parts = append(parts, p.Errors.String())
	}
	return strings.Join(parts, "\n")
}

// PlainText formats p for text/plain responses, ensuring a localized heading is present.
func (p Problem) PlainText(status int, langTag language.Tag) string {
	body := p.String()
	if p.Title != "" {
		return body
	}
	heading := i18n.Translate(langTag, i18n.CommonErrorSummaryTitle)
	if status >= http.StatusInternalServerError {
		heading = i18n.Translate(langTag, i18n.CommonErrorService)
	}
	if body == "" {
		return heading
	}
	if strings.HasPrefix(body, heading) {
		return body
	}
	return heading + "\n" + body
}

func ProblemSchemas() map[routepath.Path]schema.RootFunc {
	return map[routepath.Path]schema.RootFunc{
		ProblemGenericPath: ProblemGenericSchema,
		ProblemErrorsPath:  ProblemsErrorsSchema,
		errs.SchemaPath:    errs.Schema,
	}
}
