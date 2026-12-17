package transport

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gitB3tter/httpkit/mediatype"
)

// appends a header name to Vary only if it is not already present.
func AddVaryOnce(h http.Header, value string) {
	addHeaderValueOnce(h, "Vary", value)
}

func SetAllowRead(w http.ResponseWriter) {
	w.Header().Set("Allow", strings.Join([]string{http.MethodGet, http.MethodHead, http.MethodOptions}, ", "))
}

func SetContentType(w http.ResponseWriter, mt mediatype.Type) {
	w.Header().Set("Content-Type", mt.String())
}

func addHeaderValueOnce(h http.Header, key, value string) {
parts:
	for part := range strings.SplitSeq(value, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		existing := h.Values(key)
		if len(existing) == 0 {
			h.Set(key, part)
			continue
		}
		for _, val := range existing {
			for item := range strings.SplitSeq(val, ",") {
				if strings.EqualFold(strings.TrimSpace(item), part) {
					continue parts
				}
			}
		}
		h.Set(key, strings.Join(existing, ", ")+", "+part)
	}
}

func SetHeaders(dst, src http.Header) {
	for key, vals := range src {
		canonical := http.CanonicalHeaderKey(key)
		if canonical == "Vary" {
			for _, v := range vals {
				AddVaryOnce(dst, v)
			}
			continue
		}
		dst[canonical] = slices.Clone(vals)
	}
}
