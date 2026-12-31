package di

import (
	_ "embed"
	"fmt"
	"strconv"
	"text/template"

	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/core"
)

const outDir = "internal/di"

var (
	//go:embed repository.gen.go.tpl
	repositoryTemplate string
	//go:embed usecase.gen.go.tpl
	usecaseTemplate string
	//go:embed handler.gen.go.tpl
	handlerTemplate string
)

// NewRepository は 全entityのrepositoryをコンテナに登録するコードを生成するGeneratorを返す。
func NewRepository() *core.Generator {
	return newGenerator("repository", repositoryTemplate)
}

// NewUsecase は 全serviceのusecaseをコンテナに登録するコードを生成するGeneratorを返す。
func NewUsecase() *core.Generator {
	return newGenerator("usecase", usecaseTemplate)
}

// NewHandler は 全serviceのhandlerを、コンテナとconnectのサーバーに登録するコードを生成するGeneratorを返す。
func NewHandler() *core.Generator {
	return newGenerator("handler", handlerTemplate)
}

func newGenerator(name, text string) *core.Generator {
	funcs := template.FuncMap{
		"modulePath":     func() string { return core.ModulePath },
		"connectImports": connectImports,
		"connectAlias":   connectAlias,
	}
	return &core.Generator{
		Name:     "di/" + name,
		Template: template.Must(template.New(name).Funcs(funcs).Parse(text)),
		Filename: name + ".gen.go",
		OutDir:   outDir,
	}
}

// connectImport は connectのパッケージのimportを表す。
type connectImport struct {
	Alias string // importの別名(例: apipbconnect)
	Path  string
}

// connectImports は connectのパッケージのimportを、重複なしで返す。
// 同じパッケージに複数のprotoがあると、importパスが重複する。
// パスが違ってもパッケージ名が同じことがあるので、2つ目からは別名に番号を付ける(例: apipbconnect2)。
func connectImports(files []*core.File) []connectImport {
	var imports []connectImport
	seen := map[string]bool{}
	count := map[string]int{}
	for _, f := range files {
		p, name := f.ConnectImportPath(), f.ConnectPackage()
		if seen[p] {
			continue
		}
		seen[p] = true
		count[name]++
		alias := name
		if n := count[name]; n > 1 {
			alias += strconv.Itoa(n)
		}
		imports = append(imports, connectImport{Alias: alias, Path: p})
	}
	return imports
}

// connectAlias は fileのconnectのパッケージに付けた別名を返す。
func connectAlias(files []*core.File, file *core.File) (string, error) {
	for _, i := range connectImports(files) {
		if i.Path == file.ConnectImportPath() {
			return i.Alias, nil
		}
	}
	return "", fmt.Errorf("%s is not imported", file.ConnectImportPath())
}
