package entity

{{ range .Messages }}
type {{.GoName}} struct {
{{- range .Fields }}
    {{.GoName}} {{.GoType}}
{{- end }}
}
{{ if .Table }}
// {{.GoName}}PK は {{.GoName}}の主キー。
type {{.GoName}}PK struct {
{{- range .PKFields }}
    {{.GoName}} {{.GoType}}
{{- end }}
}

type {{.GoName}}Slice []*{{.GoName}}
{{ end }}
{{- end }}
