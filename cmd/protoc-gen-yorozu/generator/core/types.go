package core

import (
	"fmt"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// goType は protoのフィールドに対応するGoの型名を返す。
func goType(f *protogen.Field) (string, error) {
	if f.Desc.IsMap() {
		return "", unsupported(f)
	}

	t, err := scalarGoType(f)
	if err != nil {
		return "", err
	}

	switch {
	case f.Desc.IsList():
		return "[]" + t, nil
	case f.Desc.HasOptionalKeyword():
		return "*" + t, nil
	default:
		return t, nil
	}
}

// apiGoType は APIのprotoのフィールドに対応するGoの型名を返す。
// goTypeと違い、messageも使える。messageの型名にはsuffixを付ける(例: User → *UserOutput)。
func apiGoType(f *protogen.Field, suffix string) (string, error) {
	// proto3のoptionalは、内部ではoneofとして扱われる
	if f.Oneof != nil && !f.Oneof.Desc.IsSynthetic() {
		return "", fmt.Errorf("%s: oneof is not supported", f.Desc.FullName())
	}
	if f.Desc.IsMap() {
		return "", unsupported(f)
	}

	switch {
	case f.Desc.Kind() == protoreflect.MessageKind && f.Desc.IsList():
		return "[]*" + f.Message.GoIdent.GoName + suffix, nil
	case f.Desc.Kind() == protoreflect.MessageKind:
		return "*" + f.Message.GoIdent.GoName + suffix, nil
	case f.Desc.Kind() == protoreflect.BytesKind && !f.Desc.IsList():
		// []byteはnilで「指定なし」を表せるので、optionalでもポインタにしない
		return "[]byte", nil
	default:
		return goType(f)
	}
}

func scalarGoType(f *protogen.Field) (string, error) {
	switch f.Desc.Kind() {
	case protoreflect.BoolKind:
		return "bool", nil
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		return "int32", nil
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		return "uint32", nil
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return "int64", nil
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return "uint64", nil
	case protoreflect.FloatKind:
		return "float32", nil
	case protoreflect.DoubleKind:
		return "float64", nil
	case protoreflect.StringKind:
		return "string", nil
	case protoreflect.BytesKind:
		return "[]byte", nil
	default:
		// 必要になった型から順次追加する
		return "", unsupported(f)
	}
}

func unsupported(f *protogen.Field) error {
	return fmt.Errorf("unsupported field type: %s (%s)", f.Desc.FullName(), f.Desc.Kind())
}
