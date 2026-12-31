package ddl

import (
	_ "embed"
	"fmt"
	"strings"
	"text/template"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/core"
)

//go:embed ddl.sql.tpl
var ddlTemplate string

// New は DDLを生成するGeneratorを返す。
func New() *core.Generator {
	funcs := template.FuncMap{"definitions": definitions}
	return &core.Generator{
		Name:     "ddl",
		Template: template.Must(template.New("ddl").Funcs(funcs).Parse(ddlTemplate)),
		Suffix:   ".sql",
		OutDir:   "db/schema",
	}
}

// 下記はSQLのみで使う関数なのでcoreには移動させない

// definitions は CREATE TABLEの括弧の中を返す。
func definitions(m *core.EntityMessage) (string, error) {
	var lines []string

	// カラム
	for _, f := range m.Fields {
		t, err := columnType(f)
		if err != nil {
			return "", err
		}
		null := "NOT NULL"
		if f.Optional {
			null = "NULL"
		}
		lines = append(lines, fmt.Sprintf("  `%s` %s %s", f.Name, t, null))
	}

	// PRIMARY KEY
	lines = append(lines, fmt.Sprintf("  PRIMARY KEY (%s)", columnList(m.Table.PrimaryKey)))

	// インデックス
	for _, idx := range m.Table.Indexes {
		key := "KEY"
		if idx.Unique {
			key = "UNIQUE KEY"
		}
		lines = append(lines, fmt.Sprintf("  %s `%s` (%s)", key, idx.Name, columnList(idx.Columns)))
	}

	return strings.Join(lines, ",\n"), nil
}

// columnList は カラム名を `a`, `b` の形にする。
func columnList(names []string) string {
	quoted := make([]string, 0, len(names))
	for _, n := range names {
		quoted = append(quoted, "`"+n+"`")
	}
	return strings.Join(quoted, ", ")
}

// columnType は フィールドに対応するMySQLの型を返す。
func columnType(f *core.EntityField) (string, error) {
	// schema.typeの指定を優先する
	if f.ColumnType != "" {
		return f.ColumnType, nil
	}
	if f.Repeated {
		return "", fmt.Errorf("%s: repeated requires schema.type", f.FullName)
	}

	switch f.Kind {
	case protoreflect.StringKind:
		return "VARCHAR(255)", nil
	case protoreflect.BoolKind:
		return "BOOLEAN", nil
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		return "INT", nil
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		return "INT UNSIGNED", nil
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return "BIGINT", nil
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return "BIGINT UNSIGNED", nil
	case protoreflect.FloatKind:
		return "FLOAT", nil
	case protoreflect.DoubleKind:
		return "DOUBLE", nil
	case protoreflect.BytesKind:
		return "BLOB", nil
	default:
		return "", fmt.Errorf("unsupported column type: %s (%s)", f.FullName, f.Kind)
	}
}
