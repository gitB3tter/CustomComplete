package docs

import (
	"customcomplete/internal/constraints"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/routes"
	"customcomplete/internal/schema"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	_ "embed"
	"net/http"
	"strings"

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
	Linkrels    linkrels
	Responses   responseTable
	Operations  []operationDoc
	Spec        *attachment
}

func (h *docsHandler) initResources(baseTemplates *ui.BaseTemplates) error {
	for _, pat := range h.meta.SortedPatterns() {
		mp := h.meta[pat]
		if mp == nil || mp.DocPath.IsZero() {
			continue
		}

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
			if staticPath, ok := pat.(httpath.Path); ok {
				pageLinks = append(pageLinks,
					weblinking.New(weblinking.Describes, staticPath.URL()).
						WithTitle(mp.Title(langTag)),
				)
			}
			links[langTag] = pageLinks
		}

		htmlBytes, err := baseTemplates.Prebake(mediatypes.HTML, []string{resourceTmplHTML}, data)
		if err != nil {
			return err
		}
		mdBytes, err := baseTemplates.Prebake(mediatypes.Markdown, []string{resourceTmplMD}, data)
		if err != nil {
			return err
		}

		h.cache[mp.DocPath] = transport.NewCachePath(mp.DocPath, escapes, links).
			With(mediatypes.HTML, htmlBytes).
			With(mediatypes.Markdown, mdBytes)
	}
	return nil
}

func (h *docsHandler) buildResourceDoc(langTag language.Tag, pat httpath.Pattern, mp *meta.Path) resourceDoc {
	T := i18n.Func(langTag)
	homeLink := weblinking.New(weblinking.Up, routes.RootPath.URL()).WithTitle(T(i18n.NavigationHome))
	docsLink := weblinking.New(weblinking.Up, routes.DocsPath.URL()).WithTitle(T(i18n.NavigationDocumentation))

	paramSchemas := mp.PathParams()
	var pathParams []field
	for _, p := range pat.Params() {
		s := paramSchemas[p]
		pathParams = append(pathParams, field{
			Name:        string(p),
			Required:    T(i18n.CommonYes),
			Type:        formatSchemaType(s.Type),
			Constraints: formatConstraints(langTag, s),
			Description: s.Description,
		})
	}

	title := mp.Title(langTag)
	rels := linkrels{Context: title}
	for _, l := range mp.Links() {
		target := h.meta[l.Pattern()]
		targetTitle := l.Pattern().String()
		var targetDoc httpath.Path
		if target != nil {
			targetTitle = target.Title(langTag)
			targetDoc = target.DocPath
		}
		rels.Links = append(rels.Links, linkrel{
			Rel:         l.Rel(),
			RelLink:     extensionRelLink(l.Rel()),
			Title:       targetTitle,
			TargetDoc:   targetDoc,
			Description: l.Description(langTag),
		})
	}

	respTable := responseTable{Context: title}
	for _, r := range mp.Get().Responses {
		var att *attachment
		if r.Schema != nil {
			if id := r.Schema(langTag).ID; !id.IsZero() {
				att = h.attachmentFor(langTag, id, mediatypes.SchemaJSON)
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
					req.Schema = h.attachmentFor(langTag, root.ID, mediatypes.SchemaJSON)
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
					req.Schema = h.attachmentFor(langTag, root.ID, mediatypes.SchemaJSON)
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
		if mp.Put.MaxContentSize > 0 {
			op.MaxContentSizeFmt = i18n.FormatBytesLocale(mp.Put.MaxContentSize, langTag)
		}
		for _, r := range mp.Get().Responses {
			req := request{
				ContentType: r.Type,
				Label:       mediaTypeLabel(langTag, r.Type),
			}
			if r.Schema != nil {
				root := r.Schema(langTag)
				req.Fields = formatFields(langTag, root)
				if !root.ID.IsZero() {
					req.Schema = h.attachmentFor(langTag, root.ID, mediatypes.SchemaJSON)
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
			if target := h.meta[mp.Delete.Redirect]; target != nil {
				op.RedirectTitle = target.Title(langTag)
				op.RedirectDoc = target.DocPath
			}
		}
		ops = append(ops, op)
	}

	var spec *attachment
	if !mp.SpecPath.IsZero() {
		spec = h.attachmentFor(langTag, mp.SpecPath, mediatypes.OpenAPIJSON)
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
		Linkrels:    rels,
		Responses:   respTable,
		Operations:  ops,
		Spec:        spec,
	}
}

func mediaTypeLabel(langTag language.Tag, typ mediatypes.Type) string {
	if tm, ok := schema.Meta(langTag, typ); ok && tm.Label != "" {
		return tm.Label
	}
	return typ.StringNoParams()
}

func (h *docsHandler) attachmentFor(langTag language.Tag, path httpath.Path, mediaType mediatypes.Type) *attachment {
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
