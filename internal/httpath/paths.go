package httpath

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type ExpandError struct {
	Path    Pattern
	Missing []PathParam
	Invalid []PathParam // invalid literal segment
}

func (e *ExpandError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "httpath: expand %s:", e.Path)
	if len(e.Missing) > 0 {
		fmt.Fprintf(&b, " missing %v", e.Missing)
	}
	if len(e.Invalid) > 0 {
		if len(e.Missing) > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, " invalid %v", e.Invalid)
	}
	return b.String()
}

// Pattern is a HTTP route path pattern, implemented only by
// [Path] (static, 0 params) and [PathTemplate] (parameterized, >=1 param).
//
// Both implementations are comparable. The zero value is invalid.
type Pattern interface {
	// String returns the canonical '/'-rooted pattern string.
	String() string
	// Params returns the unique, valid [PathParam] names required by Expand.
	Params() []PathParam
	// Expand substitutes each {name} path segment from params.
	// Any non-nil error related to params has concrete type *ExpandError.
	Expand(map[PathParam]string) (Path, error)
	IsZero() bool
	pattern()
}

var (
	_ Pattern = Path{}
	_ Pattern = PathTemplate{}
)

func MustPathParam(name string) PathParam {
	if !isValidWildcardName(name) {
		panic("httpath: invalid path param")
	}
	return PathParam(name)
}

type PathParam string

func MustPath(s string) Path {
	path, err := ParsePath(s)
	if err != nil {
		panic(fmt.Errorf("httpath: must path: %s", err.Error()))
	}
	return path
}

func ParsePath(s string) (Path, error) {
	if s == "" || s[0] != '/' {
		return Path{}, fmt.Errorf("httpath: path %q must start with '/'", s)
	}
	if s == "/" {
		return Path{raw: "/"}, nil
	}

	for seg := range strings.SplitSeq(s[1:], "/") {
		if err := validateLiteralSegment(seg); err != nil {
			return Path{}, fmt.Errorf("httpath: path %q: %w", s, err)
		}
	}
	return Path{raw: s}, nil
}

// An unescaped RFC 3986 path-absolute
// (like url.URL.Path, with the extra invariants that it starts with a single '/', contains neither consecutive '/' nor only single or consecutive '.')
type Path struct {
	raw string
}

func (p Path) Join(elem ...string) Path {
	if p.IsZero() {
		panic("httpath: Join on zero Path")
	}
	if len(elem) == 0 {
		return p
	}
	return Path{raw: join(p.raw, elem...)}
}

func (p Path) String() string {
	return p.raw
}

func (p Path) Params() []PathParam {
	return nil
}

func (p Path) IsZero() bool {
	return p == Path{}
}

func (p Path) Expand(_ map[PathParam]string) (Path, error) {
	return p, nil
}

func (p Path) JoinParam(param PathParam) PathTemplate {
	if p.raw == "/" {
		return PathTemplate{
			raw: p.raw + "{" + string(param) + "}",
		}
	} else {
		return PathTemplate{
			raw: p.raw + "/{" + string(param) + "}",
		}
	}
}

func (p Path) URL() url.URL {
	return url.URL{Path: p.raw}
}

func (p Path) Fragment(id string) string {
	if id == "" {
		return p.raw
	}
	return p.raw + "#" + id
}

func (p Path) MarshalText() ([]byte, error) {
	return []byte(p.raw), nil
}

func (Path) pattern() {}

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

func (pt PathTemplate) JoinParam(name PathParam) PathTemplate {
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

// --- shared helpers ---

func join(raw string, elem ...string) string {
	var b strings.Builder
	if raw != "/" {
		b.WriteString(raw)
	}
	for _, segment := range elem {
		if err := validateLiteralSegment(segment); err != nil {
			panic(fmt.Errorf("httpath: join: %w", err))
		}
		b.WriteByte('/')
		b.WriteString(segment)
	}
	return b.String()
}

// validateLiteralSegment checks invariants for a single non-wildcard path segment.
func validateLiteralSegment(seg string) error {
	if seg == "" {
		return fmt.Errorf("empty path segment")
	}
	if !utf8.ValidString(seg) {
		return fmt.Errorf("segment %q is not valid UTF-8", seg)
	}
	if seg == "." || seg == ".." {
		return errors.New("dot-segment")
	}
	for i := range len(seg) {
		b := seg[i]
		if b < 0x20 || b == 0x7f {
			return fmt.Errorf("segment %q contains control byte 0x%02x", seg, b)
		}
		if b == '/' || b == '{' || b == '}' || b == '?' || b == '#' {
			return fmt.Errorf("segment %q must not contain %q", seg, b)
		}
	}
	return nil
}

// parseWildcardSegment parses a single '{...}' segment containing only a single-segment wildcard ({name}).
func parseWildcardSegment(seg string) (PathParam, error) {
	if len(seg) < 3 || seg[0] != '{' || seg[len(seg)-1] != '}' {
		return "", fmt.Errorf("malformed wildcard %q", seg)
	}
	rawName := seg[1 : len(seg)-1]
	if strings.ContainsAny(rawName, "{}.") {
		return "", fmt.Errorf("nested braces or . in %q", seg)
	}

	if !isValidWildcardName(rawName) {
		return "", fmt.Errorf("invalid param name %q", rawName)
	}
	return PathParam(rawName), nil
}

// isValidWildcardName matches net/http isValidWildcardName
func isValidWildcardName(s string) bool {
	if s == "" {
		return false
	}
	// Valid Go identifier.
	for i, c := range s {
		if !unicode.IsLetter(c) && c != '_' && (i == 0 || !unicode.IsDigit(c)) {
			return false
		}
	}
	return true
}
