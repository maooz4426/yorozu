package entity

import (
	_ "embed"
	"text/template"

	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/core"
)

//go:embed entity.gen.go.tpl
var entityTemplate string

// New は entityを生成するGeneratorを返す。
func New() *core.Generator {
	return &core.Generator{
		Name:     "entity",
		Template: template.Must(template.New("entity").Parse(entityTemplate)),
		Suffix:   ".gen.go",
		OutDir:   "internal/domain/entity",
	}
}
