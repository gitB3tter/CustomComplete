package meta

import (
	"customcomplete/internal/cache"
	"customcomplete/internal/i18n"
	"customcomplete/internal/schema"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/prefer"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

func (r Resource) Methods() []string {
	methods := make([]string, 0, 7)
	methods = append(methods, http.MethodGet, http.MethodHead, http.MethodOptions)
	if r.Post != nil {
		methods = append(methods, http.MethodPost)
	}
	if r.Patch != nil {
		methods = append(methods, http.MethodPatch)
	}
	if r.Put != nil {
		methods = append(methods, http.MethodPut)
	}
	if r.Delete != nil {
		methods = append(methods, http.MethodDelete)
	}
	slices.Sort(methods)
	return methods
}

func (r Resource) methods() string {
	return strings.Join(r.Methods(), ", ")
}

func (r Resource) Get() Get {
	return r.get
}

type Error struct {
	Schema      routepath.Path
	Description i18n.TranslateFuncNoArgs
}

type Get struct {
	Responses    Responses
	CacheControl cache.Control
	QueryParams  []QueryParam
	Errors       map[int]Error
}

type QueryParam struct {
	Name        string
	Schema      schema.Schema
	Description i18n.TranslateFuncNoArgs
	Required    bool
	Accepts     []routepath.Pattern
}

func (get Get) QueryParam(name string) (QueryParam, bool) {
	for _, qp := range get.QueryParams {
		if qp.Name == name {
			return qp, true
		}
	}
	return QueryParam{}, false
}

func (get Get) ResponseTypes() (responsetypes mediatype.Types) {
	for _, response := range get.Responses {
		responsetypes = append(responsetypes, response.Type)
	}
	return responsetypes
}

func (get Get) MaxContentSize() int64 {
	return get.Responses[0].Schema(language.English).XConstraints.MaxBytes
}

func (get Get) CacheControlFor(typ mediatype.Type) cache.Control {
	for _, response := range get.Responses {
		if response.Type == typ && response.CacheControl != "" {
			return response.CacheControl
		}
	}
	return get.CacheControl
}

type Response struct {
	Type         mediatype.Type
	Schema       schema.RootFunc
	CacheControl cache.Control
	EtagStrong   bool
}

type Responses []Response

func (r Responses) Schema(typ mediatype.Type) schema.RootFunc {
	for _, response := range r {
		if response.Type == typ {
			return response.Schema
		}
	}
	return nil
}

type Post struct {
	Requests             map[mediatype.Type]schema.RootFunc
	MaxContentSize       int64
	Preferences          prefer.Preferences
	SuccessStatus        int
	Resource             routepath.Pattern
	PreconditionRequired bool
}

func (post Post) validate() error {
	if len(post.Requests) == 0 {
		return errors.New("no content types")
	}
	for ct := range post.Requests {
		if ct.IsZero() {
			return errors.New("zero content type")
		}
	}
	if post.MaxContentSize <= 0 {
		return errors.New("maxContentSize <= 0")
	}
	if post.SuccessStatus < http.StatusOK || post.SuccessStatus >= http.StatusMultipleChoices {
		return fmt.Errorf("invalid success status %d", post.SuccessStatus)
	}
	if post.SuccessStatus == http.StatusCreated && (post.Resource == nil || post.Resource.IsZero()) {
		return errors.New("201 Created requires Resource")
	}
	return nil
}

func (post Post) ContentTypes() mediatype.Types {
	return mediatype.Types(slices.Collect(maps.Keys(post.Requests))).Sorted()
}

type Patch struct {
	ContentTypes         mediatype.Types
	MaxContentSize       int64
	Preferences          prefer.Preferences
	PreconditionRequired bool
}

func (patch Patch) validate() error {
	if len(patch.ContentTypes) == 0 {
		return errors.New("no content types")
	}
	for _, ct := range patch.ContentTypes {
		if ct.IsZero() {
			return errors.New("zero content type")
		}
	}
	if patch.MaxContentSize <= 0 {
		return errors.New("maxContentSize <= 0")
	}
	return nil
}

type Put struct {
	PreconditionRequired bool
}

type Delete struct {
	Fallback             routepath.Pattern
	Redirect             routepath.Pattern
	PreconditionRequired bool
	Success              i18n.TranslateFuncNoArgs
}

func (del Delete) validate() error {
	if del.Redirect == nil || del.Redirect.IsZero() {
		return errors.New("redirect is missing")
	}
	if del.Fallback != nil && del.Fallback.IsZero() {
		return errors.New("fallback is zero")
	}
	return nil
}
