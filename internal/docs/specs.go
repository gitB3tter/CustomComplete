package docs

import (
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"customcomplete/internal/transport"
	"customcomplete/internal/weblinking"
	"encoding/json"
	"net/http"
	"strconv"

	"golang.org/x/text/language"
)

type openAPIDoc struct {
	OpenAPI string                     `json:"openapi"`
	Info    openAPIInfo                `json:"info"`
	Paths   map[string]openAPIPathItem `json:"paths"`
}

type openAPIInfo struct {
	Title       string `json:"title"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
}

type openAPIPathItem struct {
	Parameters []openAPIParam    `json:"parameters,omitempty"`
	Get        *openAPIOperation `json:"get,omitempty"`
	Post       *openAPIOperation `json:"post,omitempty"`
	Patch      *openAPIOperation `json:"patch,omitempty"`
	Put        *openAPIOperation `json:"put,omitempty"`
	Delete     *openAPIOperation `json:"delete,omitempty"`
}

type openAPIParam struct {
	Name     string        `json:"name"`
	In       string        `json:"in"`
	Required bool          `json:"required"`
	Schema   schema.Schema `json:"schema"`
}

type openAPIOperation struct {
	Summary     string                     `json:"summary,omitempty"`
	Description string                     `json:"description,omitempty"`
	RequestBody *openAPIRequestBody        `json:"requestBody,omitempty"`
	Responses   map[string]openAPIResponse `json:"responses"`
}

type openAPIRequestBody struct {
	Required bool                        `json:"required,omitempty"`
	Content  map[string]openAPIMediaType `json:"content"`
}

type openAPIResponse struct {
	Description string                      `json:"description"`
	Content     map[string]openAPIMediaType `json:"content,omitempty"`
}

type openAPIMediaType struct {
	Schema schema.Schema `json:"schema"`
}

func (h *docsHandler) initSpecs() error {
	content := make(map[language.Tag][]byte, len(i18n.SupportedLanguages))
	escapes := make(map[language.Tag]weblinking.Link, len(i18n.SupportedLanguages))
	links := make(map[language.Tag]weblinking.Links, len(i18n.SupportedLanguages))

	for _, langTag := range i18n.SupportedLanguages {
		T := i18n.Func(langTag)
		b, err := json.Marshal(buildOpenAPI(h.meta, langTag))
		if err != nil {
			return err
		}
		content[langTag] = b

		upLink := weblinking.New(weblinking.Up, routes.DocsPath.URL()).
			WithTitle(T(i18n.NavigationDocumentation))
		escapes[langTag] = upLink
		links[langTag] = weblinking.Links{
			weblinking.New(weblinking.Self, routes.DocsSpecsPath.URL()).
				WithTitle(T(i18n.NavigationDocsSpecs)).
				WithType(mediatypes.OpenAPIJSON),
			upLink,
		}
	}

	h.cache[routes.DocsSpecsPath] = transport.NewCachePath(routes.DocsSpecsPath, escapes, links).
		With(mediatypes.OpenAPIJSON, content)
	return nil
}

func buildOpenAPI(m meta.Meta, langTag language.Tag) openAPIDoc {
	T := i18n.Func(langTag)

	defaultErr := problemResponse(transport.ProblemGenericPath, http.StatusText(http.StatusInternalServerError))
	validationErr := problemResponse(transport.ProblemErrorsPath, http.StatusText(http.StatusUnprocessableEntity))

	patterns := m.SortedPatterns()
	paths := make(map[string]openAPIPathItem, len(patterns))
	for _, pat := range patterns {
		mp := m[pat]
		if mp == nil {
			continue
		}

		var item openAPIPathItem

		pathParams := mp.PathParams()
		for _, param := range pat.Params() {
			item.Parameters = append(item.Parameters, openAPIParam{
				Name:     string(param),
				In:       "path",
				Required: true,
				Schema:   pathParams[param],
			})
		}

		item.Get = &openAPIOperation{
			Summary:     mp.Title(langTag),
			Description: mp.Description(langTag),
			Responses: map[string]openAPIResponse{
				"200": {
					Description: mp.Description(langTag),
					Content:     mediaContentForResponses(mp.Get().Responses, langTag),
				},
				"default": defaultErr,
			},
		}

		if mp.Post != nil {
			reqContent := make(map[string]openAPIMediaType, len(mp.Post.Requests))
			for _, ct := range mp.Post.ContentTypes() {
				s := schema.New(schema.String)
				if fn := mp.Post.Requests[ct]; fn != nil {
					s = schema.Ref(fn(langTag).ID)
				}
				reqContent[ct.StringNoParams()] = openAPIMediaType{Schema: s}
			}

			code := mp.Post.SuccessStatus
			if code == 0 {
				code = http.StatusOK
			}
			successResp := openAPIResponse{
				Description: http.StatusText(code),
			}
			if code != http.StatusNoContent {
				targetResponses := mp.Get().Responses
				if mp.Post.Resource != nil && m[mp.Post.Resource] != nil {
					targetResponses = m[mp.Post.Resource].Get().Responses
				}
				successResp.Content = mediaContentForResponses(targetResponses, langTag)
			}

			item.Post = &openAPIOperation{
				Summary: mp.Title(langTag),
				RequestBody: &openAPIRequestBody{
					Required: true,
					Content:  reqContent,
				},
				Responses: map[string]openAPIResponse{
					strconv.Itoa(code): successResp,
					"422":              validationErr,
					"default":          defaultErr,
				},
			}
		}

		if mp.Patch != nil {
			reqContent := make(map[string]openAPIMediaType, len(mp.Patch.ContentTypes))
			for _, ct := range mp.Patch.ContentTypes {
				s := schema.Schema{Type: schema.Object}
				if fn := mp.PatchSchema(ct); fn != nil {
					s = schema.Ref(fn(langTag).ID)
				}
				reqContent[ct.StringNoParams()] = openAPIMediaType{Schema: s}
			}
			item.Patch = &openAPIOperation{
				Summary: mp.Title(langTag),
				RequestBody: &openAPIRequestBody{
					Required: true,
					Content:  reqContent,
				},
				Responses: map[string]openAPIResponse{
					"200": {
						Description: http.StatusText(http.StatusOK),
						Content:     mediaContentForResponses(mp.Get().Responses, langTag),
					},
					"204": {
						Description: http.StatusText(http.StatusNoContent),
					},
					"422":     validationErr,
					"default": defaultErr,
				},
			}
		}

		if mp.Put != nil {
			item.Put = &openAPIOperation{
				Summary: mp.Title(langTag),
				RequestBody: &openAPIRequestBody{
					Required: true,
					Content:  mediaContentForResponses(mp.Get().Responses, langTag),
				},
				Responses: map[string]openAPIResponse{
					"204": {
						Description: http.StatusText(http.StatusNoContent),
					},
					"422":     validationErr,
					"default": defaultErr,
				},
			}
		}

		if mp.Delete != nil {
			item.Delete = &openAPIOperation{
				Summary: mp.Title(langTag),
				Responses: map[string]openAPIResponse{
					"204": {
						Description: http.StatusText(http.StatusNoContent),
					},
					"default": defaultErr,
				},
			}
		}

		paths[pat.String()] = item
	}

	return openAPIDoc{
		OpenAPI: "3.1.0",
		Info: openAPIInfo{
			Title:       T(i18n.ApplicationName),
			Version:     "0.1.0",
			Description: T(i18n.HomeSubtitle),
		},
		Paths: paths,
	}
}

func mediaContentForResponses(responses meta.Responses, langTag language.Tag) map[string]openAPIMediaType {
	content := make(map[string]openAPIMediaType, len(responses))
	for _, resp := range responses {
		var s schema.Schema
		switch {
		case resp.Schema != nil:
			s = schema.Ref(resp.Schema(langTag).ID)
		case resp.Type.SharesSyntax(mediatypes.JSON):
			s = schema.Schema{Type: schema.Object}
		default:
			s = schema.New(schema.String)
		}
		content[resp.Type.StringNoParams()] = openAPIMediaType{Schema: s}
	}
	return content
}

func problemResponse(path httpath.Path, desc string) openAPIResponse {
	return openAPIResponse{
		Description: desc,
		Content: map[string]openAPIMediaType{
			mediatypes.ProblemJSON.StringNoParams(): {
				Schema: schema.Ref(path),
			},
		},
	}
}
