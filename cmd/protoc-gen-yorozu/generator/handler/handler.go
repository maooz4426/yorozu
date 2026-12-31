package handler

import (
	_ "embed"
	"fmt"
	"text/template"

	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/core"
)

//go:embed handler.gen.go.tpl
var handlerTemplate string

// New は connectのhandlerの実装を生成するGeneratorを返す。
func New() *core.Generator {
	funcs := template.FuncMap{
		"modulePath": func() string { return core.ModulePath },
		"lowerFirst": core.LowerFirst,
		"toInput":    toInput,
		"fromOutput": fromOutput,
	}
	return &core.Generator{
		Name:     "handler",
		Template: template.Must(template.New("handler").Funcs(funcs).Parse(handlerTemplate)),
		Suffix:   "_handler.gen.go",
		OutDir:   "internal/handler",
	}
}

// toInput は dtoのフィールドからInputの値を作る式を返す(例: m.Id、toUserInput(m.User))。
func toInput(f *core.APIField) string {
	return convert(f, "m."+f.DTOName, "to%sInput")
}

// fromOutput は Outputのフィールドからdtoの値を作る式を返す(例: o.ID、fromUserOutput(o.User))。
func fromOutput(f *core.APIField) string {
	return convert(f, "o."+f.GoName, "from%sOutput")
}

// convert は 値valueを変換する式を返す。message以外は、dtoとusecaseで型が同じなのでそのまま渡す。
func convert(f *core.APIField, value, funcFormat string) string {
	if f.DTOMessage == "" {
		return value
	}
	fn := fmt.Sprintf(funcFormat, f.DTOMessage)
	if f.Repeated {
		return fmt.Sprintf("convertSlice(%s, %s)", value, fn)
	}
	return fmt.Sprintf("%s(%s)", fn, value)
}
