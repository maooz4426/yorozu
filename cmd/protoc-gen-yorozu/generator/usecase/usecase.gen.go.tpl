package usecase

import (
	"context"

	"{{ modulePath }}/internal/usecase/input"
	"{{ modulePath }}/internal/usecase/output"
)

{{ range .Services }}
type {{ .Usecase }} interface {
{{- range .Methods }}
	{{ .GoName }}(ctx context.Context, in *input.{{ .Input.GoName }}) (*output.{{ .Output.GoName }}, error)
{{- end }}
}
{{ end }}
