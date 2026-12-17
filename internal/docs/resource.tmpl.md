{{define "body" -}}
# {{.Base.Title}}

{{.Description}}

- **{{T "DocsDocMethods"}}:** `{{.Pattern}}` — `{{.Methods}}`
{{if .PathParams}}
## {{T "DocsDocPathParamsTitle"}}

{{template "docs_fields" .PathParams}}
{{- end -}}
{{if .QueryParams}}
## {{T "DocsDocQueryParamsTitle"}}

{{template "docs_fields" .QueryParams}}
{{- end -}}
{{if .Linkrels.Links}}
## {{T "DocsDocLinkrelsTitle"}}

{{template "docs_linkrels" .Linkrels}}
{{- end -}}
{{if .Responses.Rows}}
## {{T "DocsDocResponseTypesTitle"}}

{{template "docs_responsetypes" .Responses}}
{{- end -}}
{{if .Operations}}
## {{T "DocsDocOperationsTitle"}}
{{range .Operations}}
### `{{.Method}}`
{{if .ContentTypes}}- **{{T "DocsDocResponseTypesHeadType"}}:** {{range $i, $ct := .ContentTypes}}{{if $i}}, {{end}}`{{$ct.String}}`{{end}}
{{end -}}
{{if .MaxContentSizeFmt}}- **{{T "DocsDocMaxSize"}}:** {{.MaxContentSizeFmt}}
{{end -}}
{{if .Preferences}}- **{{T "DocsDocPreferences"}}:** {{range $i, $p := .Preferences}}{{if $i}}, {{end}}`{{$p}}`{{end}}
{{end -}}
{{if .RedirectTitle}}- **{{T "DocsDocRedirect"}}:** {{if not .RedirectDoc.IsZero}}[{{.RedirectTitle}}]({{.RedirectDoc}}){{else}}{{.RedirectTitle}}{{end}}
{{end -}}
{{range .Requests}}
#### `{{.ContentType.String}}` ({{.Label}})
{{if .Fields}}
{{template "docs_fields" .Fields}}
{{- end -}}
{{with .Schema}}
- **{{T "DocsDocSchema"}}:** [{{.Filename}}]({{.Path}}) ({{.TypeMeta.Label}}{{if .FileSizeFmt}}, {{.FileSizeFmt}}{{end}})
{{end -}}
{{end -}}
{{end -}}
{{- end -}}
{{with .Spec}}
## {{T "DocsFiles"}}

- [{{.Filename}}]({{.Path}}) ({{.TypeMeta.Label}}{{if .FileSizeFmt}}, {{.FileSizeFmt}}{{end}})
{{end -}}
{{end}}
