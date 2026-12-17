package httpath

import (
	"errors"
	"fmt"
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

func MustPathParam(name string) PathParam {
	if !isValidWildcardName(name) {
		panic("httpath: invalid path param")
	}
	return PathParam(name)
}

// PathParam is a valid single-segment route parameter name created via [MustPathParam].
// Zero or unparsed values are invalid.
type PathParam string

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
	Match(path string) (map[PathParam]string, bool)
	IsZero() bool
	pattern()
}

var (
	_ Pattern = Path{}
	_ Pattern = PathTemplate{}
)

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
