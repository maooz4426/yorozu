package output

{{ range .Outputs }}
type {{ .GoName }} struct {
{{- range .Fields }}
	{{ .GoName }} {{ .GoType }}
{{- end }}
}
{{ end }}
