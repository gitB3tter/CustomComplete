package docs

import (
	"customcomplete/internal/constraints"
	"customcomplete/internal/i18n"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	_ "embed"
	"net/http"
	"strings"

	"github.com/gitB3tter/httpkit/routepath"

	"github.com/gitB3tter/httpkit/weblinking"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

var (
	//go:embed resource.tmpl.html
	resourceTmplHTML string
	//go:embed resource.tmpl.md
	resourceTmplMD string
)

type resourceDoc struct {
	Base        ui.BaseDataHTML
	Title       string
	Pattern     string
	Methods     string
	Description string
	PathParams  []field
	QueryParams []field
	Linkrels    linkrels
	Responses   responseTable
	Operations  []operationDoc
	Spec        *attachment
}

func (h *docsHandler) initResources(baseTemplates *ui.BaseTemplates) error {
	for _, pat := range h.meta.SortedPatterns() {
		mp := h.meta.MustResource(pat)

		data := make(map[language.Tag]any, len(i18n.SupportedLanguages))
		escapes := make(map[language.Tag]weblinking.Link, len(i18n.SupportedLanguages))
		links := make(map[language.Tag]weblinking.Links, len(i18n.SupportedLanguages))

		for _, langTag := range i18n.SupportedLanguages {
			T := i18n.Func(langTag)
			docsLink := weblinking.New(weblinking.Up, routes.DocsPath.URL()).
				WithTitle(T(i18n.NavigationDocumentation))

			data[langTag] = h.buildResourceDoc(langTag, pat, mp)
			escapes[langTag] = docsLink

			pageLinks := weblinking.Links{
				weblinking.New(weblinking.Self, mp.DocPath.URL()).
					WithTitle(docsTitle(langTag, mp.Title(langTag))),
				docsLink,
			}
			if staticPath, ok := pat.(routepath.Path); ok {
				pageLinks = append(pageLinks,
					weblinking.New(weblinking.Describes, staticPath.URL()).
						WithTitle(mp.Title(langTag)),
				)
			}
			links[langTag] = pageLinks
		}

		htmlBytes, err := baseTemplates.Prebake(mediatype.HTML, []string{resourceTmplHTML}, data)
		if err != nil {
			return err
		}
		mdBytes, err := baseTemplates.Prebake(mediatype.Markdown, []string{resourceTmplMD}, data)
		if err != nil {
			return err
		}

		h.cache[mp.DocPath] = transport.NewCachePath(mp.DocPath, escapes, links).
			With(mediatype.HTML, htmlBytes).
			With(mediatype.Markdown, mdBytes)
	}
	return nil
}

func (h *docsHandler) buildResourceDoc(langTag language.Tag, pat routepath.Pattern, mp *meta.Resource) resourceDoc {
	T := i18n.Func(langTag)
	homeLink := weblinking.New(weblinking.Up, routes.RootPath.URL()).WithTitle(T(i18n.NavigationHome))
	docsLink := weblinking.New(weblinking.Up, routes.DocsPath.URL()).WithTitle(T(i18n.NavigationDocumentation))

	paramSchemas := mp.PathParams()
	var pathParams []field
	for _, p := range pat.Params() {
		s := paramSchemas[p]
		pathParams = append(pathParams, field{
			Name:        p.String(),
			Required:    T(i18n.CommonYes),
			Type:        formatSchemaType(s.Type),
			Constraints: formatConstraints(langTag, s),
			Description: s.Description,
		})
	}

	var queryParams []field
	for _, qp := range mp.Get().QueryParams {
		req := T(i18n.CommonNo)
		if qp.Required {
			req = T(i18n.CommonYes)
		}
		qpConstraints := formatConstraints(langTag, qp.Schema)
		for _, acc := range qp.Accepts {
			qpConstraints = append(qpConstraints, h.meta.MustResource(acc).Title(langTag))
		}
		queryParams = append(queryParams, field{
			Name:        qp.Name,
			Required:    req,
			Type:        formatSchemaType(qp.Schema.Type),
			Constraints: qpConstraints,
			Description: qp.Description(langTag),
		})
	}

	title := mp.Title(langTag)
	rels := linkrels{Context: title}
	for _, l := range mp.Links() {
		if l.IsExternal() {
			targetDoc, _ := l.Pattern().(routepath.Path)
			rels.Links = append(rels.Links, linkrel{
				Rel:         l.Rel(),
				RelLink:     extensionRelLink(l.Rel()),
				Title:       l.Title(langTag),
				TargetDoc:   targetDoc,
				Description: l.Description(langTag),
			})
			continue
		}
		target := h.meta.MustResource(l.Pattern())
		rels.Links = append(rels.Links, linkrel{
			Rel:         l.Rel(),
			RelLink:     extensionRelLink(l.Rel()),
			Title:       target.Title(langTag),
			TargetDoc:   target.DocPath,
			Description: l.Description(langTag),
		})
	}

	respTable := responseTable{Context: title}
	for _, r := range mp.Get().Responses {
		var att *attachment
		if r.Schema != nil {
			if id := r.Schema(langTag).ID; !id.IsZero() {
				att = h.attachmentFor(langTag, id, mediatype.SchemaJSON)
			}
		}
		respTable.Rows = append(respTable.Rows, responseRow{
			Type:         r.Type,
			Label:        mediaTypeLabel(langTag, r.Type),
			CacheControl: mp.Get().CacheControlFor(r.Type),
			Schema:       att,
		})
	}

	var ops []operationDoc
	if mp.Post != nil {
		op := operationDoc{
			Method:       http.MethodPost,
			ContentTypes: mp.Post.ContentTypes(),
			Preferences:  mp.Post.Preferences,
		}
		if mp.Post.MaxContentSize > 0 {
			op.MaxContentSizeFmt = i18n.FormatBytesLocale(mp.Post.MaxContentSize, langTag)
		}
		for _, ct := range op.ContentTypes {
			req := request{
				ContentType: ct,
				Label:       mediaTypeLabel(langTag, ct),
			}
			if fn := mp.Post.Requests[ct]; fn != nil {
				root := fn(langTag)
				req.Fields = formatFields(langTag, root)
				if !root.ID.IsZero() {
					req.Schema = h.attachmentFor(langTag, root.ID, mediatype.SchemaJSON)
				}
			}
			op.Requests = append(op.Requests, req)
		}
		ops = append(ops, op)
	}

	if mp.Patch != nil {
		op := operationDoc{
			Method:       http.MethodPatch,
			ContentTypes: mp.Patch.ContentTypes.Sorted(),
			Preferences:  mp.Patch.Preferences,
		}
		if mp.Patch.MaxContentSize > 0 {
			op.MaxContentSizeFmt = i18n.FormatBytesLocale(mp.Patch.MaxContentSize, langTag)
		}
		for _, ct := range op.ContentTypes {
			req := request{
				ContentType: ct,
				Label:       mediaTypeLabel(langTag, ct),
			}
			if fn := mp.PatchSchema(ct); fn != nil {
				root := fn(langTag)
				req.Fields = formatFields(langTag, root)
				if !root.ID.IsZero() {
					req.Schema = h.attachmentFor(langTag, root.ID, mediatype.SchemaJSON)
				}
			}
			op.Requests = append(op.Requests, req)
		}
		ops = append(ops, op)
	}

	if mp.Put != nil {
		op := operationDoc{
			Method:       http.MethodPut,
			ContentTypes: mp.Get().ResponseTypes(),
		}
		op.MaxContentSizeFmt = i18n.FormatBytesLocale(mp.Get().MaxContentSize(), langTag)
		for _, r := range mp.Get().Responses {
			req := request{
				ContentType: r.Type,
				Label:       mediaTypeLabel(langTag, r.Type),
			}
			if r.Schema != nil {
				root := r.Schema(langTag)
				req.Fields = formatFields(langTag, root)
				if !root.ID.IsZero() {
					req.Schema = h.attachmentFor(langTag, root.ID, mediatype.SchemaJSON)
				}
			}
			op.Requests = append(op.Requests, req)
		}
		ops = append(ops, op)
	}

	if mp.Delete != nil {
		op := operationDoc{
			Method: http.MethodDelete,
		}
		if mp.Delete.Redirect != nil {
			op.RedirectTitle = mp.Delete.Redirect.String()
			if target, ok := h.meta.Resource(mp.Delete.Redirect); ok {
				op.RedirectTitle = target.Title(langTag)
				op.RedirectDoc = target.DocPath
			}
		}
		ops = append(ops, op)
	}

	var spec *attachment
	if specsPath := h.meta.SpecsPath(); !specsPath.IsZero() {
		spec = h.attachmentFor(langTag, specsPath, mediatype.OpenAPIJSON)
	}

	return resourceDoc{
		Base: ui.BaseDataHTML{
			Title:           docsTitle(langTag, title),
			MetaDescription: mp.Description(langTag),
			Lang:            langTag,
			Breadcrumbs:     weblinking.Ancestors(homeLink, docsLink),
		},
		Title:       title,
		Pattern:     pat.String(),
		Methods:     strings.Join(mp.Methods(), ", "),
		Description: mp.Description(langTag),
		PathParams:  pathParams,
		QueryParams: queryParams,
		Linkrels:    rels,
		Responses:   respTable,
		Operations:  ops,
		Spec:        spec,
	}
}

func mediaTypeLabel(langTag language.Tag, typ mediatype.Type) string {
	if tm, ok := schema.Meta(langTag, typ); ok && tm.Label != "" {
		return tm.Label
	}
	return typ.Essence()
}

func (h *docsHandler) attachmentFor(langTag language.Tag, path routepath.Path, mediaType mediatype.Type) *attachment {
	label := strings.Trim(strings.ReplaceAll(path.String(), "/", "-"), "-")
	if label == "" {
		label = "resource"
	}
	var fileSizeFmt string
	if cache, ok := h.cache[path]; ok {
		if size, ok := cache.GetSize(mediaType, langTag); ok {
			fileSizeFmt = i18n.FormatBytesLocale(int64(size), langTag)
		}
	}
	typeMeta, _ := schema.Meta(langTag, mediaType)
	return &attachment{
		Path:        path,
		Filename:    constraints.DeriveSafeFilename(label),
		FileSizeFmt: fileSizeFmt,
		Type:        mediaType,
		TypeMeta:    typeMeta,
	}
}
