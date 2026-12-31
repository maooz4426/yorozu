package main

import (
	"bytes"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/core"
	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/ddl"
	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/di"
	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/entity"
	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/handler"
	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/mysql"
	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/repository"
	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/usecase"
)

func main() {
	protogen.Options{}.Run(func(p *protogen.Plugin) error {
		// proto3のoptionalに対応していることを宣言
		p.SupportedFeatures = uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL)

		if err := generateFiles(p); err != nil {
			return err
		}
		return generateDI(p)
	})
}

// generateFiles は protoごとにファイルを生成する。
func generateFiles(p *protogen.Plugin) error {
	// proto/entityのファイルから生成するもの
	entityGenerators := []*core.Generator{
		entity.New(),
		ddl.New(),
		repository.New(),
		mysql.New(),
	}
	// proto/rpc/apiのファイルから生成するもの
	apiGenerators := []*core.Generator{
		usecase.New(),
		usecase.NewInput(),
		usecase.NewOutput(),
		handler.New(),
	}

	for _, file := range p.Files {
		// 生成不可であればスキップ
		if !file.Generate {
			continue
		}

		if core.IsEntity(file) {
			if err := run(p, file, entityGenerators); err != nil {
				return err
			}
		}
		if core.IsAPI(file) {
			if err := run(p, file, apiGenerators); err != nil {
				return err
			}
		}
	}

	return nil
}

// generateDI は 全protoをまとめて、DIの登録のファイルを生成する。
// 対象のprotoがなくても、空の登録を生成する。
func generateDI(p *protogen.Plugin) error {
	var entityFiles, apiFiles []*core.File
	for _, file := range p.Files {
		if !file.Generate || (!core.IsEntity(file) && !core.IsAPI(file)) {
			continue
		}
		data, err := core.NewFile(file)
		if err != nil {
			return err
		}
		if len(data.Messages) > 0 {
			entityFiles = append(entityFiles, data)
		}
		if len(data.Services) > 0 {
			apiFiles = append(apiFiles, data)
		}
	}

	if err := runAll(p, entityFiles, di.NewRepository()); err != nil {
		return err
	}
	return runAll(p, apiFiles, di.NewUsecase(), di.NewHandler())
}

// run は 1つのprotoファイルに対して、渡されたgeneratorをすべて実行する。
func run(p *protogen.Plugin, file *protogen.File, generators []*core.Generator) error {
	data, err := core.NewFile(file)
	if err != nil {
		return err
	}
	// messageもserviceもないファイルはスキップ
	if len(data.Messages) == 0 && len(data.Services) == 0 {
		return nil
	}

	for _, g := range generators {
		content, err := g.Render(data)
		if err != nil {
			return err
		}

		// 生成する内容がなければスキップ
		if len(bytes.TrimSpace(content)) == 0 {
			continue
		}

		// ファイルを生成
		if err := core.Generate(p, file, g, content); err != nil {
			return err

		}
	}

	return nil
}

// runAll は 全protoのデータをまとめて渡し、generatorをすべて実行する。
func runAll(p *protogen.Plugin, files []*core.File, generators ...*core.Generator) error {
	for _, g := range generators {
		content, err := g.Render(files)
		if err != nil {
			return err
		}
		if err := core.GenerateAll(p, g, content); err != nil {
			return err
		}
	}
	return nil
}
