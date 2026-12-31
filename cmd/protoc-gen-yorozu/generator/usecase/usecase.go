package usecase

import (
	_ "embed"
	"text/template"

	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/core"
)

const (
	// 手書きの実装(例: user_usecase.go)と見分けるため、interfaceだけ別の名前にする
	interfaceSuffix = "_usecase_interface.gen.go"
	suffix          = "_usecase.gen.go"
)

var (
	//go:embed usecase.gen.go.tpl
	usecaseTemplate string
	//go:embed input.gen.go.tpl
	inputTemplate string
	//go:embed output.gen.go.tpl
	outputTemplate string
)

// New は usecaseのinterfaceを生成するGeneratorを返す。
func New() *core.Generator {
	funcs := template.FuncMap{"modulePath": func() string { return core.ModulePath }}
	return &core.Generator{
		Name:     "usecase",
		Template: template.Must(template.New("usecase").Funcs(funcs).Parse(usecaseTemplate)),
		Suffix:   interfaceSuffix,
		OutDir:   "internal/usecase",
	}
}

// NewInput は usecaseのInputを生成するGeneratorを返す。
func NewInput() *core.Generator {
	return &core.Generator{
		Name:     "input",
		Template: template.Must(template.New("input").Parse(inputTemplate)),
		Suffix:   suffix,
		OutDir:   "internal/usecase/input",
	}
}

// NewOutput は usecaseのOutputを生成するGeneratorを返す。
func NewOutput() *core.Generator {
	return &core.Generator{
		Name:     "output",
		Template: template.Must(template.New("output").Parse(outputTemplate)),
		Suffix:   suffix,
		OutDir:   "internal/usecase/output",
	}
}
