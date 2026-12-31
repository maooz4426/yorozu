package core

import (
	"path"
	"slices"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// テンプレートに渡すデータ構造
type File struct {
	Messages []*EntityMessage

	// ここから下は APIのprotoだけで使う。それ以外では空
	Services      []*Service
	Inputs        []*APIMessage // Inputと、その中で使うmessageの構造体(例: GetUserInput)
	Outputs       []*APIMessage // Outputと、その中で使うmessageの構造体(例: GetUserOutput、UserOutput)
	DTOPackage    string        // dtoのパッケージ名(例: apipb)
	DTOImportPath string        // dtoのパッケージのimportパス
}

// ConnectPackage は protoc-gen-connect-goが生成するパッケージの名前を返す(例: apipbconnect)。
func (f *File) ConnectPackage() string {
	return f.DTOPackage + "connect"
}

// ConnectImportPath は protoc-gen-connect-goが生成するパッケージのimportパスを返す。
// パッケージはdtoの下にできる。
func (f *File) ConnectImportPath() string {
	return path.Join(f.DTOImportPath, f.ConnectPackage())
}

// EntityMessage は entityのmessageを持つ。
type EntityMessage struct {
	GoName string // message名(例: Card)
	Name   string // protoでのmessage名(例: Card)
	Fields []*EntityField
	Table  *Table // テーブルの定義。entityでなければnil
}

// APIMessage は InputまたはOutputの構造体と、対応するdtoを持つ。
type APIMessage struct {
	GoName string // 構造体名(例: GetUserInput)
	DTO    string // APIで使うdtoの名前(例: GetUserRequest)
	Fields []*APIField
}

// Field は entityとAPIで共通の、構造体のフィールドを持つ。
type Field struct {
	GoName   string // フィールド名(例: ID)
	GoType   string // Goの型名(例: string)
	Repeated bool   // repeatedが付いているか
}

// EntityField は Fieldに、DBで使う値を足す。
type EntityField struct {
	Field
	Name       string            // protoでのフィールド名(例: id)
	FullName   string            // パッケージ名を含む名前(例: entity.User.id)。エラーの表示に使う
	Kind       protoreflect.Kind // protoでの型(例: StringKind)
	Optional   bool              // optionalが付いているか
	ColumnType string            // DBの型の上書き(例: CHAR(36))。指定がなければ空
}

// APIField は Fieldに、dtoとの変換に使う値を足す。
type APIField struct {
	Field
	DTOName    string // dtoでのフィールド名(例: Id)
	DTOMessage string // 型がmessageのとき、そのdtoの名前(例: User)。それ以外では空
}

// NewFile は protogen.File からテンプレートに渡すデータを作る。
func NewFile(file *protogen.File) (*File, error) {
	if IsAPI(file) {
		return newAPIFile(file)
	}

	data := &File{}
	for _, m := range file.Messages {

		// msgを抽出
		msg := &EntityMessage{
			GoName: m.GoIdent.GoName,
			Name:   string(m.Desc.Name()),
		}

		// テーブルの定義を抽出
		table, err := newTable(file, m)
		if err != nil {
			return nil, err
		}
		msg.Table = table

		// fieldを抽出
		for _, field := range m.Fields {
			t, err := goType(field)
			if err != nil {
				return nil, err
			}
			msg.Fields = append(msg.Fields, &EntityField{
				Field:      newField(field, t),
				Name:       string(field.Desc.Name()),
				FullName:   string(field.Desc.FullName()),
				Kind:       field.Desc.Kind(),
				Optional:   field.Desc.HasOptionalKeyword(),
				ColumnType: fieldSchema(field).GetType(),
			})
		}
		// tplに書き込むデータに落とし込み
		data.Messages = append(data.Messages, msg)

	}
	return data, nil
}

// PKFields は PRIMARY KEYのフィールドを返す。
func (m *EntityMessage) PKFields() []*EntityField {
	return m.filterFields(true)
}

// NonPKFields は PRIMARY KEY以外のフィールドを返す。
func (m *EntityMessage) NonPKFields() []*EntityField {
	return m.filterFields(false)
}

func (m *EntityMessage) filterFields(pk bool) []*EntityField {
	var fields []*EntityField
	for _, f := range m.Fields {
		if m.Table != nil && slices.Contains(m.Table.PrimaryKey, f.Name) == pk {
			fields = append(fields, f)
		}
	}
	return fields
}

// newField は entityとAPIで共通の値を取り出す。
func newField(f *protogen.Field, goType string) Field {
	return Field{GoName: goFieldName(f), GoType: goType, Repeated: f.Desc.IsList()}
}

// goFieldName は Goのフィールド名を返す。末尾のIdはIDにする(例: UserId → UserID)。
func goFieldName(f *protogen.Field) string {
	if name, ok := strings.CutSuffix(f.GoName, "Id"); ok {
		return name + "ID"
	}
	return f.GoName
}
