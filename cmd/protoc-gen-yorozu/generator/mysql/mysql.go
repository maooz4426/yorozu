package mysql

import (
	_ "embed"
	"fmt"
	"strings"
	"text/template"

	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/core"
)

//go:embed mysql.gen.go.tpl
var mysqlTemplate string

// New は repositoryのMySQL実装を生成するGeneratorを返す。
func New() *core.Generator {
	funcs := template.FuncMap{
		"modulePath":               func() string { return core.ModulePath },
		"lowerFirst":               core.LowerFirst,
		"args":                     args,
		"selectAllQuery":           selectAllQuery,
		"selectByPKQuery":          selectByPKQuery,
		"selectByPKForUpdateQuery": selectByPKForUpdateQuery,
		"insertQuery":              insertQuery,
		"updateQuery":              updateQuery,
		"deleteQuery":              deleteQuery,
	}
	return &core.Generator{
		Name:     "mysql",
		Template: template.Must(template.New("mysql").Funcs(funcs).Parse(mysqlTemplate)),
		Suffix:   ".gen.go",
		OutDir:   "internal/infra/mysql",
	}
}

func selectAllQuery(m *core.EntityMessage) string {
	return fmt.Sprintf("SELECT %s FROM `%s` ORDER BY %s",
		columns(m.Fields, ", ", ""), m.Table.Name, columns(m.PKFields(), ", ", ""))
}

func selectByPKQuery(m *core.EntityMessage) string {
	return fmt.Sprintf("SELECT %s FROM `%s` WHERE %s",
		columns(m.Fields, ", ", ""), m.Table.Name, columns(m.PKFields(), " AND ", " = ?"))
}

func selectByPKForUpdateQuery(m *core.EntityMessage) string {
	return selectByPKQuery(m) + " FOR UPDATE"
}

func insertQuery(m *core.EntityMessage) string {
	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(m.Fields)), ", ")
	return fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s)",
		m.Table.Name, columns(m.Fields, ", ", ""), placeholders)
}

func updateQuery(m *core.EntityMessage) string {
	return fmt.Sprintf("UPDATE `%s` SET %s WHERE %s",
		m.Table.Name, columns(m.NonPKFields(), ", ", " = ?"), columns(m.PKFields(), " AND ", " = ?"))
}

func deleteQuery(m *core.EntityMessage) string {
	return fmt.Sprintf("DELETE FROM `%s` WHERE %s",
		m.Table.Name, columns(m.PKFields(), " AND ", " = ?"))
}

// columns は カラム名を `a` の形にし、suffixを付けてsepでつなぐ(例: `a` = ? AND `b` = ?)。
func columns(fields []*core.EntityField, sep, suffix string) string {
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		names = append(names, "`"+f.Name+"`"+suffix)
	}
	return strings.Join(names, sep)
}

// args は 変数のフィールドを引数の形に並べる(例: row.ID, row.Name)。
func args(variable string, fields []*core.EntityField) (string, error) {
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		// スライスはdatabase/sqlでそのまま読み書きできない
		if f.Repeated {
			return "", fmt.Errorf("%s: repeated is not supported in repository", f.FullName)
		}
		names = append(names, variable+"."+f.GoName)
	}
	return strings.Join(names, ", "), nil
}
