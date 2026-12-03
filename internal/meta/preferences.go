package meta

import (
	"customcomplete/internal/httparts"
	"net/http"
	"slices"
	"strings"
)

type Preference string

type Preferences []Preference

const (
	ReturnMinimal        Preference = "return=minimal"
	ReturnRepresentation Preference = "return=representation"
	HandlingLenient      Preference = "handling=lenient"
	HandlingStrict       Preference = "handling=strict"
)

func (p Preferences) Has(pref Preference) bool {
	return slices.Contains(p, pref)
}

func ParsePreferences(h http.Header) Preferences {
	segments := httparts.SplitList(strings.Join(h.Values("Prefer"), ","), ',')
	var preferences Preferences
	seen := make(map[string]struct{})
	for _, segment := range segments {
		if key, prefer, ok := parsePreferSegment(segment); ok {
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			preferences = append(preferences, prefer)
		}
	}
	return preferences
}

func parsePreferSegment(segment string) (string, Preference, bool) {
	//currently no preference w. possibly escaped ';' nor params supported
	preference, _, _ := strings.Cut(segment, ";")
	key, val, hasVal := strings.Cut(preference, "=")
	key = strings.ToLower(strings.TrimSpace(key))
	val = strings.Trim(strings.TrimSpace(val), "\"")
	if !hasVal {
		return "", "", false
	}
	switch key {
	case "return":
		if val == "minimal" {
			return key, ReturnMinimal, true
		}
		if val == "representation" {
			return key, ReturnRepresentation, true
		}
	case "handling":
		if val == "lenient" {
			return key, HandlingLenient, true
		}
		if val == "strict" {
			return key, HandlingStrict, true
		}

	}

	return "", "", false
}
