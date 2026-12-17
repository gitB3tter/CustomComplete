package httpath

import (
	"fmt"
	"slices"
	"strings"
)

func MustPathTemplate(s string) PathTemplate {
	pt, err := ParsePathTemplate(s)
	if err != nil {
		panic(err)
	}
	return pt
}

// ParsePathTemplate validates a Go http.ServeMux-style route pattern containing
// at least one single-segment wildcard ({name}).
func ParsePathTemplate(s string) (PathTemplate, error) {
	if s == "" || s[0] != '/' {
		return PathTemplate{}, fmt.Errorf("httpath: template %q must start with '/'", s)
	}
	if s == "/" {
		return PathTemplate{}, fmt.Errorf("httpath: template %q has no wildcards (use ParsePath)", s)
	}

	var seen []PathParam
	for segment := range strings.SplitSeq(s[1:], "/") {
		if !strings.ContainsAny(segment, "{}") {
			if err := validateLiteralSegment(segment); err != nil {
				return PathTemplate{}, fmt.Errorf("httpath: template %q: %w", s, err)
			}
			continue
		}

		name, err := parseWildcardSegment(segment)
		if err != nil {
			return PathTemplate{}, fmt.Errorf("httpath: template %q: %w", s, err)
		}

		if slices.Contains(seen, name) {
			return PathTemplate{}, fmt.Errorf("httpath: template %q: duplicate param %q", s, name)
		}
		seen = append(seen, name)
	}

	if len(seen) == 0 {
		return PathTemplate{}, fmt.Errorf("httpath: template %q has no wildcards (use ParsePath)", s)
	}
	return PathTemplate{raw: s}, nil
}

type PathTemplate struct {
	raw string
}

func (pt PathTemplate) String() string {
	return pt.raw
}

func (pt PathTemplate) Params() []PathParam {
	var params []PathParam
	for seg := range strings.SplitSeq(pt.raw, "/") {
		if len(seg) > 2 && seg[0] == '{' && seg[len(seg)-1] == '}' {
			name := seg[1 : len(seg)-1]
			if name != "" && !slices.Contains(params, PathParam(name)) {
				params = append(params, PathParam(name))
			}
		}
	}
	return params
}

func (pt PathTemplate) IsZero() bool {
	return pt == PathTemplate{}
}

// Expand substitutes each {name} path segment from params.
// Any non-nil error has concrete type *ExpandError.
func (pt PathTemplate) Expand(params map[PathParam]string) (Path, error) {
	var b strings.Builder
	b.Grow(len(pt.raw))
	var missing, invalid []PathParam
	first := true
	for seg := range strings.SplitSeq(pt.raw, "/") {
		if len(seg) > 2 && seg[0] == '{' && seg[len(seg)-1] == '}' {
			name := PathParam(seg[1 : len(seg)-1])
			val, ok := params[name]
			if !ok {
				if !slices.Contains(missing, name) {
					missing = append(missing, name)
				}
			} else if validateLiteralSegment(val) != nil {
				if !slices.Contains(invalid, name) {
					invalid = append(invalid, name)
				}
			} else {
				seg = val
			}
		}
		if len(missing) == 0 && len(invalid) == 0 {
			if !first {
				b.WriteByte('/')
			}
			first = false
			b.WriteString(seg)
		}
	}
	if len(missing) > 0 || len(invalid) > 0 {
		return Path{}, &ExpandError{
			Path:    pt,
			Missing: missing,
			Invalid: invalid,
		}
	}
	return ParsePath(b.String())
}

func (pt PathTemplate) Match(str string) (params map[PathParam]string, ok bool) {
	if pt.IsZero() {
		return nil, false
	}
	path, err := ParsePath(str)
	if err != nil {
		return
	}
	segPT := strings.Split(pt.raw, "/")
	segPath := strings.Split(path.raw, "/")
	if len(segPath) != len(segPT) {
		return
	}
	params = make(map[PathParam]string, len(segPT))
	for i := 0; i < len(segPT); i++ {
		if len(segPT[i]) > 2 && segPT[i][0] == '{' && segPT[i][len(segPT[i])-1] == '}' {
			params[PathParam(segPT[i][1:len(segPT[i])-1])] = segPath[i]
		} else if segPT[i] != segPath[i] {
			return nil, false
		}
	}
	return params, true
}

func (pt PathTemplate) JoinParam(name PathParam) PathTemplate {
	if pt.IsZero() {
		panic("httpath: JoinParam on zero PathTemplate")
	}
	if slices.Contains(pt.Params(), name) {
		panic("httpath: duplicate param")
	}
	pt.raw += "/{" + string(name) + "}"
	return pt
}

func (pt PathTemplate) Join(elem ...string) PathTemplate {
	if pt.IsZero() {
		panic("httpath: Join on zero PathTemplate")
	}
	if len(elem) == 0 {
		return pt
	}
	return PathTemplate{raw: join(pt.raw, elem...)}
}

func (PathTemplate) pattern() {}
