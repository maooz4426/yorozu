package di

import (
	"go.uber.org/dig"
{{- if . }}

	"{{ modulePath }}/internal/usecase"
{{- end }}
)

// provideUsecases は 全serviceのusecaseを登録する。
func provideUsecases(c *dig.Container) error {
	return provideAll(c,
{{- range . }}
{{- range .Services }}
		usecase.New{{ .Usecase }},
{{- end }}
{{- end }}
	)
}
