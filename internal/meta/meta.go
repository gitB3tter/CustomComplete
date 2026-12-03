package meta

import (
	"cmp"
	"customcomplete/internal/httpath"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"customcomplete/internal/weblinking"
	"errors"
	"fmt"
	"iter"
	"slices"

	"golang.org/x/text/language"
)

type Meta map[httpath.Pattern]*Path

func MergeMeta(metas ...Meta) (Meta, error) {
	merged := make(Meta)
	var errs []error

	for _, m := range metas {
		for pattern, metaPath := range m {
			if metaPath == nil {
				errs = append(errs, fmt.Errorf("nil meta entry for path %s", pattern))
				continue
			}
			if _, err := merged.Add(*metaPath); err != nil {
				errs = append(errs, err)
			}
		}
	}

	for _, mp := range merged {
		if mp.Post != nil && mp.Post.Resource != nil && merged[mp.Post.Resource] == nil {
			errs = append(errs, fmt.Errorf("meta %s: POST resource %s not found in merged meta", mp.pattern, mp.Post.Resource))
		}
		if mp.Delete != nil {
			if mp.Delete.Fallback != nil && merged[mp.Delete.Fallback] == nil {
				errs = append(errs, fmt.Errorf("meta %s: DELETE fallback %s not found in merged meta", mp.pattern, mp.Delete.Fallback))
			}
			if mp.Delete.Redirect == nil || mp.Delete.Redirect.IsZero() {
				errs = append(errs, fmt.Errorf("meta %s: DELETE redirect is missing", mp.pattern))
			}
		}
		for _, link := range mp.links {
			if merged[link.pattern] == nil {
				errs = append(errs, fmt.Errorf("meta %s: link target %s (rel %q) not found in merged meta", mp.pattern, link.pattern, link.rel))
			}
		}
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return merged, nil
}

func (m Meta) Add(path Path) (Meta, error) {
	if _, exists := m[path.pattern]; exists {
		return nil, fmt.Errorf("duplicate meta entry for path %s", path.pattern)
	}
	m[path.pattern] = &path
	return m, nil
}

func (m Meta) MustPath(linkPath httpath.Pattern) *Path {
	if path := m[linkPath]; path != nil {
		return path
	}
	panic(fmt.Sprintf("no meta-path for %s", linkPath))
}

func (m Meta) SortedPatterns() []httpath.Pattern {
	patterns := make([]httpath.Pattern, 0, len(m))
	for pat := range m {
		if pat != nil {
			patterns = append(patterns, pat)
		}
	}
	slices.SortFunc(patterns, func(a, b httpath.Pattern) int {
		return cmp.Compare(a.String(), b.String())
	})
	return patterns
}

func (m Meta) Schemas() iter.Seq[schema.RootFunc] {
	return func(yield func(schema.RootFunc) bool) {
		for _, metaPath := range m {
			if metaPath == nil {
				continue
			}
			for _, response := range metaPath.get.Responses {
				if response.Schema != nil && !yield(response.Schema) {
					return
				}
			}
			if metaPath.Post != nil {
				for _, fn := range metaPath.Post.Requests {
					if fn != nil && !yield(fn) {
						return
					}
				}
			}
			if metaPath.Patch != nil {
				for _, ct := range metaPath.Patch.ContentTypes {
					if fn := metaPath.PatchSchema(ct); fn != nil && !yield(fn) {
						return
					}
				}
			}
		}
	}
}

func (m Meta) rootLink(langTag language.Tag) weblinking.Link {
	if rootTarget, ok := m[routes.RootPath]; ok {
		return rootTarget.weblink(routes.RootPath, langTag, weblinking.Up)
	}
	return routes.RootLinkLang(langTag)
}
