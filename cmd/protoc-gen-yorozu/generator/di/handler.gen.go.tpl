package di

import (
	"go.uber.org/dig"
{{- if . }}

	"{{ modulePath }}/internal/handler"
{{- range connectImports . }}
	{{ .Alias }} {{ printf "%q" .Path }}
{{- end }}
{{- end }}
)

// provideHandlers は 全serviceのhandlerを登録する。
func provideHandlers(c *dig.Container) error {
	return provideAll(c,
{{- range . }}
{{- range .Services }}
		handler.New{{ .Handler }},
{{- end }}
{{- end }}
	)
}

// registerHandlers は 全serviceのhandlerを、connectのサーバーに登録する。
func registerHandlers(c *dig.Container) error {
	return invokeAll(c,
{{- range $file := . }}
{{- range .Services }}
		{{ connectAlias $ $file }}.Register{{ .GoName }}Handler,
{{- end }}
{{- end }}
	)
}
