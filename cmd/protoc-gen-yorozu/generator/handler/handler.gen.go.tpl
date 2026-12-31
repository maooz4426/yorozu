package handler

import (
	"context"

	"{{ modulePath }}/internal/usecase"
	"{{ modulePath }}/internal/usecase/input"
	"{{ modulePath }}/internal/usecase/output"
	dto {{ printf "%q" .DTOImportPath }}
	{{ printf "%q" .ConnectImportPath }}
)

{{ range .Services }}
{{- $v := lowerFirst .Handler }}
{{- $iface := printf "%s.%sHandler" $.ConnectPackage .GoName }}

type {{ $v }} struct {
	uc usecase.{{ .Usecase }}
}

var _ {{ $iface }} = (*{{ $v }})(nil)

func New{{ .Handler }}(uc usecase.{{ .Usecase }}) {{ $iface }} {
	return &{{ $v }}{uc: uc}
}

{{ range .Methods }}

func (h *{{ $v }}) {{ .GoName }}(ctx context.Context, req *dto.{{ .Input.DTO }}) (*dto.{{ .Output.DTO }}, error) {
	out, err := h.uc.{{ .GoName }}(ctx, to{{ .Input.GoName }}(req))
	if err != nil {
		return nil, toConnectError(err)
	}
	if out == nil {
		return nil, toConnectError(errNilOutput)
	}
	return from{{ .Output.GoName }}(out), nil
}

{{ end }}

{{- end }}

{{- range .Inputs }}

func to{{ .GoName }}(m *dto.{{ .DTO }}) *input.{{ .GoName }} {
	if m == nil {
		return nil
	}
	return &input.{{ .GoName }}{
{{- range .Fields }}
		{{ .GoName }}: {{ toInput . }},
{{- end }}
	}
}

{{ end }}

{{- range .Outputs }}

func from{{ .GoName }}(o *output.{{ .GoName }}) *dto.{{ .DTO }} {
	if o == nil {
		return nil
	}
	return &dto.{{ .DTO }}{
{{- range .Fields }}
		{{ .DTOName }}: {{ fromOutput . }},
{{- end }}
	}
}

{{ end }}
