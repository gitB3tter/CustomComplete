package weblinking

import (
	"customcomplete/internal/httparts"
	"customcomplete/internal/mediatypes"
	"encoding/json"
	"net/url"
	"slices"
	"strings"

	"golang.org/x/text/language"
)

// IANA registered Link relation or extension Rel
type Rel string

const (
	About          Rel = "about"
	Alternate      Rel = "alternate"
	Collection     Rel = "collection"
	CreateForm     Rel = "create-form"
	DescribedBy    Rel = "describedby"
	Describes      Rel = "describes"
	EditForm       Rel = "edit-form"
	EditMedia      Rel = "edit-media"
	Enclosure      Rel = "enclosure"
	Item           Rel = "item"
	Linkset        Rel = "linkset"
	Next           Rel = "next"
	Related        Rel = "related"
	Search         Rel = "search"
	Self           Rel = "self"
	ServiceDesc    Rel = "service-desc"
	ServiceDoc     Rel = "service-doc"
	Status         Rel = "status"
	Up             Rel = "up"
	deleteFormPath     = "/docs/rels/delete-form"
	// DefaultMaxHeaderBytes is a conservative budget (2 KiB) for a serialized Link
	// header value, leaving headroom inside typical 4 KiB reverse-proxy response
	// header buffers (e.g. nginx proxy_buffer_size) and HTTP/2's 4 KiB HPACK table.
	DefaultMaxHeaderBytes = 2 << 10
)

var (
	DeleteForm Rel = Rel((&url.URL{Path: "/"}).JoinPath("docs", "rels", "delete-form").String())
)

// value in Link header and linkset
type Link struct {
	rel       Rel             `json:"-"`
	target    url.URL         `json:"-"`
	Context   *url.URL        `json:"-"`
	Type      mediatypes.Type `json:"type,omitzero"`
	Language  language.Tag    `json:"-"`
	Title     string          `json:"title,omitempty"`
	titleLang language.Tag    `json:"-"`
}

func Init(origin *url.URL) {
	if origin == nil {
		panic("weblinking.Init: nil origin")
	}

	DeleteForm = Rel(origin.JoinPath(deleteFormPath).String())
}

func New(rel Rel, target url.URL) Link {
	return Link{
		rel:    rel,
		target: target,
	}
}

// Ancestors chains an ordered slice of ancestor links (root -> ... -> parent)
// by setting each non-final link's Context (RFC 8288 anchor) to the next
// link's target. The final link keeps Context == nil (current resource).
func Ancestors(links ...Link) Links {
	out := slices.Clone(links)
	for i := 0; i < len(out)-1; i++ {
		u := out[i+1].target
		out[i].Context = &u
	}
	return out
}

func (l Link) Rel() Rel {
	return l.rel
}

func (l Link) Target() string {
	return l.target.String()
}

func (l Link) Lang() string {
	if l.Language == language.Und {
		return ""
	} else {
		return l.Language.String()
	}
}

func (l Link) WithContext(context *url.URL) Link {
	l.Context = context
	return l
}
func (l Link) WithType(typ mediatypes.Type) Link {
	l.Type = typ
	return l
}
func (l Link) WithLang(lang language.Tag) Link {
	l.Language = lang
	return l
}
func (l Link) WithTitle(title string) Link {
	l.Title = title
	return l
}
func (l Link) WithTitleLang(lang language.Tag) Link {
	l.titleLang = lang
	return l
}

func (l Link) WithQueryVal(key, val string) Link {
	u := l.target
	q := u.Query()
	q.Add(key, val)
	u.RawQuery = q.Encode()
	l.target = u
	return l
}

func (l Link) WithQuery(q url.Values) Link {
	u := l.target
	u.RawQuery = q.Encode()
	l.target = u
	return l
}

func (l Link) String() string {
	return l.stringWithSeparator("; ")
}

func (l Link) IsZero() bool {
	return l.target == (url.URL{})
}

func (l Link) MarshalBinary() ([]byte, error) {
	return []byte(l.String()), nil
}

func (l Link) stringWithSeparator(sep string) string {
	var b strings.Builder
	b.WriteByte('<')
	b.WriteString(l.target.String())
	b.WriteByte('>')
	if l.Context != nil {
		if context := l.Context.String(); context != "" {
			b.WriteString(sep)
			b.WriteString(`anchor="`)
			b.WriteString(context)
			b.WriteByte('"')
		}
	}
	b.WriteString(sep)
	b.WriteString(`rel="`)
	b.WriteString(string(l.rel))
	b.WriteByte('"')
	if !l.Type.IsZero() {
		b.WriteString(sep)
		b.WriteString(`type="`)
		b.WriteString(l.Type.String())
		b.WriteByte('"')
	}
	if l.Language != language.Und {
		b.WriteString(sep)
		b.WriteString(`hreflang="`)
		b.WriteString(l.Language.String())
		b.WriteByte('"')
	}
	if l.Title != "" {
		b.WriteString(sep)
		if httparts.IsASCII(l.Title) && l.titleLang == language.Und {
			b.WriteString(`title="`)
			b.WriteString(httparts.QuoteEscape(l.Title))
			b.WriteByte('"')
		} else {
			b.WriteString(`title*=UTF-8'`)
			if l.titleLang != language.Und {
				b.WriteString(l.titleLang.String())
			}
			b.WriteByte('\'')
			b.WriteString(httparts.PercentEncode(l.Title))
		}
	}

	return b.String()
}

func (l Link) linkTargetObject() (t linkTargetObject) {
	t.Target = l.target
	t.Type = l.Type

	if l.Language != language.Und {
		t.Language = append(t.Language, l.Language.String())
	}
	if l.titleLang != language.Und {
		t.TitleExtended = append(t.TitleExtended, titleExtended{
			Value:    l.Title,
			Language: l.titleLang.String(),
		})
	} else {
		t.Title = l.Title
	}

	return
}

type titleExtended struct {
	Value    string `json:"value"`
	Language string `json:"language"`
}

type linkTargetObject struct {
	Target        url.URL         `json:"-"`
	Type          mediatypes.Type `json:"type,omitzero"`
	Language      []string        `json:"hreflang,omitempty"`
	Title         string          `json:"title,omitempty"`
	TitleExtended []titleExtended `json:"title*,omitempty"`
}

// slice of Links that can be output both in Link Header aswell as as linkset body
type Links []Link

func (links Links) Filter(rels ...Rel) Links {
	out := make(Links, 0, len(links))
	for _, link := range links {
		if slices.Contains(rels, link.rel) {
			out = append(out, link)
		}
	}
	return out
}

func (links Links) First(rel Rel) (Link, bool) {
	for _, l := range links {
		if l.rel == rel {
			return l, true
		}
	}
	return Link{}, false
}

// Exclude returns a new slice containing all links whose relation is not in rels.
func (links Links) Exclude(rels ...Rel) Links {
	out := make(Links, 0, len(links))
	for _, link := range links {
		if !slices.Contains(rels, link.rel) {
			out = append(out, link)
		}
	}
	return out
}

func (links Links) String() string {
	var b strings.Builder
	for i, link := range links {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(link.String())
	}
	return b.String()
}

// HeaderValues formats each link as an individual Link header field value,
// suitable for emitting multiple Link header lines.
func (links Links) HeaderValues() []string {
	if len(links) == 0 {
		return nil
	}
	vals := make([]string, len(links))
	for i, link := range links {
		vals[i] = link.String()
	}
	return vals
}

// StringUpTo formats links in slice order as a comma-separated Link header value
// without exceeding maxBytes, stopping at the first link that would overflow.
// Place higher-priority links first. The second return value reports whether any
// links were omitted.
func (links Links) StringUpTo(maxBytes int) (header string, truncated bool) {
	if len(links) == 0 {
		return "", false
	}
	if maxBytes <= 0 {
		return "", true
	}
	var b strings.Builder
	b.Grow(min(maxBytes, len(links)*64))
	for i, link := range links {
		s := link.String()
		sepLen := 0
		if i > 0 {
			sepLen = 2 // ", "
		}
		if b.Len()+sepLen+len(s) > maxBytes {
			return b.String(), true
		}
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(s)
	}
	return b.String(), false
}

// StringUpToWithFallback formats links in slice order without exceeding maxBytes.
// If all links fit, fallback is omitted and truncated is false. Otherwise, as many
// leading links as fit alongside fallback (e.g. a rel="linkset" link) are included
// within maxBytes and truncated is true.
func (links Links) StringUpToWithFallback(maxBytes int, fallback Link) (header string, truncated bool) {
	full, truncated := links.StringUpTo(maxBytes)
	if !truncated || fallback.IsZero() {
		return full, truncated
	}
	fb := fallback.String()
	if len(fb) > maxBytes {
		return "", true
	}
	budget := maxBytes - 2 - len(fb)
	if budget <= 0 {
		return fb, true
	}
	prefix, _ := links.StringUpTo(budget)
	if prefix == "" {
		return fb, true
	}
	return prefix + ", " + fb, true
}

func (links Links) MarshalJSON() ([]byte, error) {
	return json.Marshal(links.linksetObject())
}

func (links Links) Linkset() string {
	var b strings.Builder
	for i, link := range links {
		if i > 0 {
			b.WriteString(",\n")
		}
		b.WriteString(link.stringWithSeparator(";\n"))
	}
	return b.String()
}

func (links Links) linksetObject() linksetObject {

	//link.Context.String()
	type contextKey string

	contextObjects := make(map[contextKey]*linkContextObject, len(links))
	for _, link := range links {
		var ctxtKey contextKey
		if link.Context != nil {
			ctxtKey = contextKey(link.Context.String())
		}

		ctxObj := contextObjects[ctxtKey]
		if ctxObj == nil {
			ctxObj = &linkContextObject{
				Context: link.Context,
				Rels:    make(map[Rel][]linkTargetObject),
			}
			contextObjects[ctxtKey] = ctxObj
		}

		ctxObj.Rels[link.rel] = appendOrMerge(ctxObj.Rels[link.rel], link)
	}

	contexts := make([]contextKey, 0, len(contextObjects))
	for key := range contextObjects {
		contexts = append(contexts, key)
	}
	slices.Sort(contexts)

	linkset := make([]linkContextObject, 0, len(contexts))
	for _, context := range contexts {
		linkset = append(linkset, *contextObjects[context])
	}

	return linksetObject{
		Linkset: linkset,
	}

}

type linksetObject struct {
	Linkset []linkContextObject `json:"linkset"`
}

type linkContextObject struct {
	Context *url.URL
	Rels    map[Rel][]linkTargetObject
}

func appendOrMerge(targets []linkTargetObject, l Link) []linkTargetObject {
	obj := l.linkTargetObject()
	href := l.target.String()
	for i := range targets {
		target := &targets[i]
		if target.Target.String() == href && target.Type == obj.Type && target.Title == obj.Title {
			target.Language = append(target.Language, obj.Language...)
			target.TitleExtended = append(target.TitleExtended, obj.TitleExtended...)
			return targets
		}
	}
	return append(targets, l.linkTargetObject())
}

func (c linkContextObject) MarshalJSON() ([]byte, error) {
	out := make(map[string]any, len(c.Rels)+1)
	if c.Context != nil {
		if anchor := c.Context.String(); anchor != "" {
			out["anchor"] = anchor
		}
	}
	for rel, targets := range c.Rels {
		out[string(rel)] = targets
	}
	return json.Marshal(out)
}

func (l linkTargetObject) MarshalJSON() ([]byte, error) {
	type Alias linkTargetObject
	return json.Marshal(struct {
		Href string `json:"href"`
		Alias
	}{
		Href:  l.Target.String(),
		Alias: Alias(l),
	})
}
