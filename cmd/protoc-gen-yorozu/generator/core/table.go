package core

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"

	optionspb "github.com/maooz4426/yorozu/pkg/pb/options"
)

// Table は DBのテーブル定義を持つ。
type Table struct {
	Name       string   // テーブル名(例: user_item)
	PrimaryKey []string // PRIMARY KEYのカラム名(例: id)
	Indexes    []*Index
}

// Index は テーブルのインデックス定義を持つ。
type Index struct {
	Name    string // インデックス名(例: idx_user_email)
	Columns []string
	Unique  bool
}

// newTable は entityのmessageからテーブル定義を作る。entityでなければnilを返す。
func newTable(file *protogen.File, m *protogen.Message) (*Table, error) {
	if !IsEntity(file) {
		return nil, nil
	}

	table := &Table{Name: ToSnakeCase(string(m.Desc.Name()))}
	// 存在チェックなどに使用する
	columns := map[string]bool{}

	// fieldのオプションからPKと1カラムのインデックスを集める
	for _, f := range m.Fields {
		name := string(f.Desc.Name())
		columns[name] = true
		s := fieldSchema(f)
		if s.GetPk() {
			if f.Desc.HasOptionalKeyword() {
				return nil, fmt.Errorf("%s: pk cannot be optional", f.Desc.FullName())
			}
			table.PrimaryKey = append(table.PrimaryKey, name)
		}
		// uniqueはインデックスを兼ねるので、両方付いていても1つだけ作る
		if s.GetUnique() || s.GetIndex() {
			table.addIndex([]string{name}, s.GetUnique())
		}
	}
	if len(table.PrimaryKey) == 0 {
		return nil, fmt.Errorf("%s: pk is required", m.Desc.FullName())
	}

	// messageのオプションから複合インデックスを集める
	opt := proto.GetExtension(m.Desc.Options(), optionspb.E_Message).(*optionspb.Message)
	for _, idx := range opt.GetIndexes() {
		if len(idx.GetColumns()) == 0 {
			return nil, fmt.Errorf("%s: index requires columns", m.Desc.FullName())
		}
		for _, c := range idx.GetColumns() {
			if !columns[c] {
				return nil, fmt.Errorf("%s: index has unknown column %q", m.Desc.FullName(), c)
			}
		}
		table.addIndex(idx.GetColumns(), idx.GetUnique())
	}

	return table, nil
}

// addIndex は テーブル名とカラム名からインデックス名を付けて追加する。
func (t *Table) addIndex(columns []string, unique bool) {
	t.Indexes = append(t.Indexes, &Index{
		Name:    "idx_" + t.Name + "_" + strings.Join(columns, "_"),
		Columns: columns,
		Unique:  unique,
	})
}

// fieldSchema は fieldに付いたschemaオプションを返す。なければnilを返す。
func fieldSchema(f *protogen.Field) *optionspb.Schema {
	return proto.GetExtension(f.Desc.Options(), optionspb.E_Field).(*optionspb.Field).GetSchema()
}
