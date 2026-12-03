package meta

import (
	"customcomplete/internal/httpath"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/schema"
	"maps"
	"net/http"
	"slices"
	"strings"
)

func (p Path) Methods() []string {
	methods := make([]string, 0, 7)
	methods = append(methods, http.MethodGet, http.MethodHead, http.MethodOptions)
	if p.Post != nil {
		methods = append(methods, http.MethodPost)
	}
	if p.Patch != nil {
		methods = append(methods, http.MethodPatch)
	}
	if p.Put != nil {
		methods = append(methods, http.MethodPut)
	}
	if p.Delete != nil {
		methods = append(methods, http.MethodDelete)
	}
	slices.Sort(methods)
	return methods
}

func (p Path) methods() string {
	return strings.Join(p.Methods(), ", ")
}

func (p Path) Get() Get {
	return p.get
}

type Get struct {
	Responses    Responses
	CacheControl CacheControl
}

func (get Get) ResponseTypes() (responsetypes mediatypes.Types) {
	for _, response := range get.Responses {
		responsetypes = append(responsetypes, response.Type)
	}
	return responsetypes
}

func (get Get) CacheControlFor(typ mediatypes.Type) CacheControl {
	for _, response := range get.Responses {
		if response.Type == typ && response.CacheControl != "" {
			return response.CacheControl
		}
	}
	return get.CacheControl
}

type Response struct {
	Type           mediatypes.Type
	Schema         schema.RootFunc
	ConsumesCookie bool
	CacheControl   CacheControl
}

type Responses []Response

func (r Responses) Schema(typ mediatypes.Type) schema.RootFunc {
	for _, response := range r {
		if response.Type == typ {
			return response.Schema
		}
	}
	return nil
}

func (r Responses) ConsumesCookie(typ mediatypes.Type) bool {
	for _, response := range r {
		if response.Type == typ {
			return response.ConsumesCookie
		}
	}
	return false
}

type Post struct {
	Requests       map[mediatypes.Type]schema.RootFunc
	MaxContentSize int64
	Preferences    Preferences
	SuccessStatus  int
	Resource       httpath.Pattern
}

func (post Post) ContentTypes() mediatypes.Types {
	return mediatypes.Types(slices.Collect(maps.Keys(post.Requests))).Sorted()
}

type Patch struct {
	ContentTypes   mediatypes.Types
	MaxContentSize int64
	Preferences    Preferences
}

type Put struct {
	MaxContentSize int64
}

type Delete struct {
	Fallback httpath.Pattern
	Redirect httpath.Pattern
}
