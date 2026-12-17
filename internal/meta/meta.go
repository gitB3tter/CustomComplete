package meta

import (
	"cmp"
	"customcomplete/internal/i18n"
	"customcomplete/internal/schema"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/weblinking"

	"golang.org/x/text/language"
)

var defaultRootPath = routepath.MustPath("/")

// Resources maps URL patterns to resource metadata before merging into a Meta registry.
type Resources map[routepath.Pattern]*Resource

func (r Resources) Add(resource Resource) (Resources, error) {
	if _, exists := r[resource.pattern]; exists {
		return nil, fmt.Errorf("duplicate meta entry for pattern %s", resource.pattern)
	}
	r[resource.pattern] = &resource
	return r, nil
}

// Config configures service-level paths needed by a Meta registry.
type Config struct {
	RootPath  routepath.Path
	SpecsPath routepath.Path
}

// Meta holds the merged set of application resources and service-level path configuration.
type Meta struct {
	resources Resources
	rootPath  routepath.Path
	specsPath routepath.Path
}

// NewMeta constructs a Meta registry from cfg and a resource map without cross-resource validation.
func NewMeta(cfg Config, resources Resources) Meta {
	rootPath := cfg.RootPath
	if rootPath.IsZero() {
		rootPath = defaultRootPath
	}
	return Meta{
		resources: maps.Clone(resources),
		rootPath:  rootPath,
		specsPath: cfg.SpecsPath,
	}
}

func MergeMeta(cfg Config, sets ...Resources) (Meta, error) {
	merged := make(Resources)
	var errs []error

	for _, s := range sets {
		for pattern, metaPath := range s {
			if metaPath == nil {
				errs = append(errs, fmt.Errorf("nil meta entry for pattern %s", pattern))
				continue
			}
			if _, err := merged.Add(*metaPath); err != nil {
				errs = append(errs, err)
			}
		}
	}

	type seenParam struct {
		pattern routepath.Pattern
		schema  schema.Schema
	}
	seenParams := make(map[routepath.Param]seenParam)

	seenDocPaths := make(map[routepath.Path]routepath.Pattern)

	for _, pattern := range sortedPatterns(merged) {
		resource := merged[pattern]
		if resource.Post != nil && resource.Post.Resource != nil && merged[resource.Post.Resource] == nil {
			errs = append(errs, fmt.Errorf("meta %s: POST resource %s not found in merged meta", resource.pattern, resource.Post.Resource))
		}
		if resource.Delete != nil {
			if resource.Delete.Fallback != nil && merged[resource.Delete.Fallback] == nil {
				errs = append(errs, fmt.Errorf("meta %s: DELETE fallback %s not found in merged meta", resource.pattern, resource.Delete.Fallback))
			}
			if resource.Delete.Redirect == nil || merged[resource.Delete.Redirect] == nil {
				errs = append(errs, fmt.Errorf("meta %s: DELETE redirect %s not found in merged meta", resource.pattern, resource.Delete.Redirect))
			}
		}
		for _, qp := range resource.get.QueryParams {
			for _, acc := range qp.Accepts {
				if merged[acc] == nil {
					errs = append(errs, fmt.Errorf("meta %s: query param %q accepts unknown resource %s", resource.pattern, qp.Name, acc))
				}
			}
		}
		for _, link := range resource.links {
			if link.external {
				continue
			}
			target := merged[link.pattern]
			if target == nil {
				errs = append(errs, fmt.Errorf("meta %s: link target %s (rel %q) not found in merged meta", resource.pattern, link.pattern, link.rel))
				continue
			}
			if link.selfQueryParam != "" {
				qp, ok := target.get.QueryParam(link.selfQueryParam)
				if !ok {
					errs = append(errs, fmt.Errorf("meta %s: link %s (rel %q) references unknown query param %q", resource.pattern, link.pattern, link.rel, link.selfQueryParam))
				} else if len(qp.Accepts) > 0 && !slices.Contains(qp.Accepts, resource.pattern) {
					errs = append(errs, fmt.Errorf("meta %s: link %s (rel %q) passes self to query param %q which does not accept %s", resource.pattern, link.pattern, link.rel, link.selfQueryParam, resource.pattern))
				}
			}
		}
		if prev, exists := seenDocPaths[resource.DocPath]; exists {
			errs = append(errs, fmt.Errorf("meta %s: duplicate DocPath %s (already used by %s)", resource.pattern, resource.DocPath, prev))
		} else {
			seenDocPaths[resource.DocPath] = resource.pattern
		}

		for _, name := range pattern.Params() {
			s := resource.pathParams[name]
			if prev, exists := seenParams[name]; exists {
				if !reflect.DeepEqual(prev.schema, s) {
					errs = append(errs, fmt.Errorf("meta %s: path param %q schema conflicts with %s", resource.pattern, name, prev.pattern))
				}
			} else {
				seenParams[name] = seenParam{pattern: resource.pattern, schema: s}
			}
		}
	}

	if len(errs) > 0 {
		return Meta{}, errors.Join(errs...)
	}
	return NewMeta(cfg, merged), nil
}

func (m Meta) Resource(pattern routepath.Pattern) (*Resource, bool) {
	res, ok := m.resources[pattern]
	return res, ok && res != nil
}

func (m Meta) MustResource(linkPath routepath.Pattern) *Resource {
	if resource := m.resources[linkPath]; resource != nil {
		return resource
	}
	panic(fmt.Sprintf("no meta-resource for %s", linkPath))
}

func (m Meta) RootPath() routepath.Path {
	if m.rootPath.IsZero() {
		return defaultRootPath
	}
	return m.rootPath
}

func (m Meta) SpecsPath() routepath.Path {
	return m.specsPath
}

func (m Meta) Parent(r *Resource) (*Resource, weblinking.Rel, bool) {
	if r == nil || r.pattern == m.RootPath() {
		return nil, "", false
	}
	for _, ml := range r.links {
		if ml.external {
			continue
		}
		switch ml.rel {
		case weblinking.Up, weblinking.About, weblinking.Collection:
			if parent, ok := m.resources[ml.pattern]; ok && parent != nil {
				return parent, ml.rel, true
			}
		}
	}
	return nil, "", false
}

func (m Meta) SortedPatterns() []routepath.Pattern {
	return sortedPatterns(m.resources)
}

func sortedPatterns(resources Resources) []routepath.Pattern {
	patterns := make([]routepath.Pattern, 0, len(resources))
	for pat := range resources {
		if pat != nil {
			patterns = append(patterns, pat)
		}
	}
	slices.SortFunc(patterns, func(a, b routepath.Pattern) int {
		return cmp.Compare(a.String(), b.String())
	})
	return patterns
}

func (m Meta) Schemas() []schema.RootFunc {
	schemas := make([]schema.RootFunc, 0)
	for _, metaPath := range m.resources {
		if metaPath == nil {
			continue
		}
		for _, response := range metaPath.get.Responses {
			if response.Schema != nil {
				schemas = append(schemas, response.Schema)
			}
		}
		if metaPath.Post != nil {
			for _, postSchema := range metaPath.Post.Requests {
				if postSchema != nil {
					schemas = append(schemas, postSchema)
				}
			}
		}
		if metaPath.Patch != nil {
			for _, ct := range metaPath.Patch.ContentTypes {
				if patchSchema := metaPath.PatchSchema(ct); patchSchema != nil {
					schemas = append(schemas, patchSchema)
				}
			}
		}
	}
	return schemas
}

func (m Meta) rootLink(langTag language.Tag) weblinking.Link {
	rootPath := m.RootPath()
	if rootTarget, ok := m.resources[rootPath]; ok && rootTarget != nil {
		return rootTarget.weblink(rootPath, langTag, weblinking.Up)
	}
	return weblinking.New(weblinking.Up, rootPath.URL()).WithTitle(i18n.Translate(langTag, i18n.NavigationHome))
}
