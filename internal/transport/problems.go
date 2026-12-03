package transport

import (
	"context"
	"customcomplete/internal/errs"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"encoding/json"
	"fmt"

	"golang.org/x/text/language"
)

// RFC 9457 Problem Details
type Problem struct {
	Type   httpath.Path `json:"type,omitzero"`
	Title  string       `json:"title,omitempty"`
	Detail string       `json:"detail,omitempty"`
}

// Extension

type Validation struct {
	Problem
	Errors errs.Fields `json:"errors,omitempty"`
}

type Conflict struct {
	Problem
	Errors errs.Fields `json:"errors,omitempty"`
}

var (
	ProblemErrorsPath  httpath.Path = routes.DocsPath.Join("problems", "errors")
	ProblemGenericPath httpath.Path = routes.DocsPath.Join("problems", "generic")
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
	}).WithTitle(T(i18n.NavigationDocsProblemsErrors))
}

func ProblemGenericSchema(langTag language.Tag) schema.Root {

	required := map[string]schema.Schema{
		"detail": schema.New(schema.String),
	}

	return schema.NewRoot(
		ProblemGenericPath,
		required,
	).WithTitle(i18n.Translate(langTag, i18n.NavigationDocsProblemsGeneric))
}

func ProblemFieldError(ctx context.Context, errsField errs.Fields, detail string) ([]byte, error) {
	T := i18n.TranslateFuncFromContext(ctx)
	problem := Validation{
		Problem: Problem{
			Type:   ProblemErrorsPath,
			Title:  T(i18n.CommonErrorSummaryTitle),
			Detail: detail,
		},
		Errors: errsField,
	}

	body, err := json.Marshal(problem)
	if err != nil {
		return nil, fmt.Errorf("Could not marshall field error problem json: %w", err)
	}
	return body, nil
}

func ProblemGeneric(detail string) ([]byte, error) {
	problem := Problem{
		Detail: detail,
	}
	body, err := json.Marshal(problem)
	if err != nil {
		return nil, fmt.Errorf("Could not marshall problem json. detail: %s, error: %w", problem.Detail, err)
	}
	return body, nil
}
