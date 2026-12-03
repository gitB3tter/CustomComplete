package meta

import (
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/schema"
	"customcomplete/internal/weblinking"
	"fmt"
	"maps"
	"slices"

	"golang.org/x/text/language"
)

type MetaPathConfig struct {
	DocPath  httpath.Path
	SpecPath httpath.Path
	Post     *Post
	Patch    *Patch
	Put      *Put
	Delete   *Delete
}

func NewMetaPath(pattern httpath.Pattern, pathParams map[httpath.PathParam]schema.Schema, title, description i18n.TranslateFuncNoArgs, get Get, links Links, config MetaPathConfig) (*Path, error) {
	if pattern == nil {
		return nil, fmt.Errorf("pattern is nil")
	}
	if pattern.IsZero() {
		return nil, fmt.Errorf("pattern is zero")
	}
	if title == nil {
		return nil, fmt.Errorf("title is nil for path %s", pattern)
	}
	if description == nil {
		return nil, fmt.Errorf("description is nil for path %s", pattern)
	}
	for _, langTag := range i18n.SupportedLanguages {
		if len(title(langTag)) == 0 {
			return nil, fmt.Errorf("title empty for lang %s", langTag.String())
		}
		if len(description(langTag)) == 0 {
			return nil, fmt.Errorf("description empty for lang %s", langTag.String())
		}
	}
	paramsInPath := pattern.Params()
	if len(pathParams) != len(paramsInPath) {
		return nil, fmt.Errorf("path params count mismatch for %s: expected %d, got %d", pattern, len(paramsInPath), len(pathParams))
	}
	for _, param := range paramsInPath {
		if _, ok := pathParams[param]; !ok {
			return nil, fmt.Errorf("schema not passed for param in path %s", param)
		}
	}
	if len(get.Responses) == 0 {
		return nil, fmt.Errorf("no GET responses for path %s", pattern)
	}
	for _, response := range get.Responses {
		if response.Type.IsZero() {
			return nil, fmt.Errorf("zero media type in GET responses for path %s", pattern)
		}
	}
	get.Responses = slices.Clone(get.Responses)
	return &Path{
		pattern:        pattern,
		title:          title,
		description:    description,
		pathParams:     maps.Clone(pathParams),
		get:            get,
		links:          links,
		MetaPathConfig: config,
	}, nil
}

type Path struct {
	pattern     httpath.Pattern
	title       i18n.TranslateFuncNoArgs
	description i18n.TranslateFuncNoArgs
	pathParams  map[httpath.PathParam]schema.Schema
	get         Get
	links       Links
	MetaPathConfig
}

func (p Path) Pattern() httpath.Pattern {
	return p.pattern
}

func (p Path) PathParams() map[httpath.PathParam]schema.Schema {
	return maps.Clone(p.pathParams)
}

func (p Path) Links() Links {
	return slices.Clone(p.links)
}

func (p Path) Title(langTag language.Tag) string {
	return p.title(langTag)
}

func (p Path) Description(langTag language.Tag) string {
	return p.description(langTag)
}

func (p Path) PatchSchema(ct mediatypes.Type) schema.RootFunc {
	if p.Patch == nil {
		return nil
	}
	if ct == mediatypes.MergePatchJSON {
		if getSchema := p.get.Responses.Schema(mediatypes.JSON); getSchema != nil {
			return func(langTag language.Tag) schema.Root {
				return getSchema(langTag).AsMergePatch()
			}
		}
	}
	return nil
}

func (p Path) weblink(path httpath.Path, langTag language.Tag, rel weblinking.Rel) weblinking.Link {
	link := weblinking.New(rel, path.URL()).WithTitle(p.title(langTag))
	if types := p.get.ResponseTypes(); len(types) == 1 {
		link = link.WithType(types[0])
	}
	return link
}

type Link struct {
	rel         weblinking.Rel
	pattern     httpath.Pattern
	description i18n.TranslateFuncNoArgs
}

func NewMetaLink(rel weblinking.Rel, pattern httpath.Pattern, description i18n.TranslateFuncNoArgs) Link {
	return Link{
		rel:         rel,
		pattern:     pattern,
		description: description,
	}
}

func (l Link) Rel() weblinking.Rel {
	return l.rel
}

func (l Link) Pattern() httpath.Pattern {
	return l.pattern
}

func (l Link) Description(langTag language.Tag) string {
	if l.description == nil {
		return ""
	}
	return l.description(langTag)
}

type Links []Link
