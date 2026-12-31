package repository

import (
	_ "embed"
	"text/template"

	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/core"
)

//go:embed repository.gen.go.tpl
var repositoryTemplate string

// New は repositoryのinterfaceを生成するGeneratorを返す。
func New() *core.Generator {
	funcs := template.FuncMap{"modulePath": func() string { return core.ModulePath }}
	return &core.Generator{
		Name:     "repository",
		Template: template.Must(template.New("repository").Funcs(funcs).Parse(repositoryTemplate)),
		Suffix:   ".gen.go",
		OutDir:   "internal/domain/repository",
	}

}
