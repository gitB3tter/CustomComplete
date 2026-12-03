{{define "docs_linkrels" -}}
| {{T "DocsDocLinkrelsHeadRelation"}} | {{T "DocsDocLinkrelsHeadTitle"}} | {{T "DocsDocLinkrelsHeadDescription"}} |
|---|---|---|
{{range .Links -}}
| {{if .RelLink}}[{{.Rel}}]({{.RelLink}}){{else}}`{{.Rel}}`{{end}} | {{if not .TargetDoc.IsZero}}[{{.Title}}]({{.TargetDoc}}){{else}}{{.Title}}{{end}} | {{.Description}} |
{{end -}}
{{end}}

{{define "docs_responsetypes" -}}
| {{T "DocsDocResponseTypesHeadType"}} | {{T "DocsDocResponseTypesHeadLabel"}} | {{T "DocsDocCacheControl"}} | {{T "DocsDocSchema"}} |
|---|---|---|---|
{{range .Rows -}}
| `{{.Type.String}}` | {{.Label}} | {{with .CacheControl}}`{{.}}`{{end}} | {{with .Schema}}[{{.Filename}}]({{.Path}}){{end}} |
{{end -}}
{{end}}

{{define "docs_fields" -}}
| {{T "DocsDocFieldsHeadName"}} | {{T "DocsDocFieldsHeadRequired"}} | {{T "DocsDocFieldsHeadType"}} | {{T "DocsDocFieldsHeadConstraints"}} | {{T "DocsDocFieldsHeadDescription"}} |
|---|---|---|---|---|
{{range . -}}
| `{{.Name}}` | {{.Required}} | {{with .Type}}`{{.}}`{{end}} | {{range $i, $c := .Constraints}}{{if $i}}, {{end}}{{$c}}{{end}} | {{.Description}} |
{{end -}}
{{end}}
