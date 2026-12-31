package di

import (
	"go.uber.org/dig"
{{- if . }}

	"{{ modulePath }}/internal/infra/mysql"
{{- end }}
)

// provideRepositories は 全entityのrepositoryを登録する。
func provideRepositories(c *dig.Container) error {
	return provideAll(c,
{{- range . }}
{{- range .Messages }}
		mysql.New{{ .GoName }}Repository,
{{- end }}
{{- end }}
	)
}
