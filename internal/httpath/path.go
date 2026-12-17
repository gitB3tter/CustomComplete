package httpath

import (
	"fmt"
	"net/url"
	"strings"
)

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

func (p Path) Match(path string) (map[PathParam]string, bool) {
	if p.IsZero() {
		return nil, false
	}
	return nil, path == p.raw
}

func (p Path) JoinParam(param PathParam) PathTemplate {
	if p.IsZero() {
		panic("httpath: JoinParam on zero Path")
	}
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
