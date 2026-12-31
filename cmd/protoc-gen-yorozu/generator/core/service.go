package core

import (
	"fmt"
	"slices"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Service は APIのprotoのserviceを持つ。
type Service struct {
	GoName  string // service名(例: UserService)
	Usecase string // usecaseのinterface名(例: UserUsecase)
	Handler string // handlerの名前(例: UserHandler)
	Methods []*Method
}

// Method は serviceのrpcを持つ。
type Method struct {
	GoName string      // rpc名(例: GetUser)
	Input  *APIMessage // requestから作る(例: GetUserInput)
	Output *APIMessage // responseから作る(例: GetUserOutput)
}

// newAPIFile は APIのprotoからテンプレートに渡すデータを作る。
func newAPIFile(file *protogen.File) (*File, error) {
	// 生成器はproto3を前提に作っているので、それ以外は受け付けない
	if file.Desc.Syntax() != protoreflect.Proto3 {
		return nil, fmt.Errorf("%s: only proto3 is supported", file.Desc.Path())
	}

	data := &File{
		DTOPackage:    string(file.GoPackageName),
		DTOImportPath: string(file.GoImportPath),
	}
	inputs := newStructs(file, "Input")
	outputs := newStructs(file, "Output")

	for _, s := range file.Services {
		name := strings.TrimSuffix(s.GoName, "Service")
		service := &Service{
			GoName:  s.GoName,
			Usecase: name + "Usecase",
			Handler: name + "Handler",
		}
		for _, m := range s.Methods {
			if m.Desc.IsStreamingClient() || m.Desc.IsStreamingServer() {
				return nil, fmt.Errorf("%s: streaming is not supported", m.Desc.FullName())
			}
			input, err := inputs.add(m.GoName, m.Input)
			if err != nil {
				return nil, err
			}
			output, err := outputs.add(m.GoName, m.Output)
			if err != nil {
				return nil, err
			}
			service.Methods = append(service.Methods, &Method{
				GoName: m.GoName,
				Input:  input,
				Output: output,
			})
		}
		data.Services = append(data.Services, service)
	}

	data.Inputs = inputs.all()
	data.Outputs = outputs.all()
	return data, nil
}

// structs は InputまたはOutputの構造体を集める。
type structs struct {
	file   *protogen.File
	suffix string // 構造体名の末尾(例: Output)
	seen   map[protoreflect.FullName]bool
	roots  []*APIMessage // rpcのrequestまたはresponse
	nested []*APIMessage // フィールドの型として使うmessage。重複なし
}

func newStructs(file *protogen.File, suffix string) *structs {
	return &structs{file: file, suffix: suffix, seen: map[protoreflect.FullName]bool{}}
}

// all は rpcの順に並べた構造体の後に、フィールドで使う構造体を並べて返す。
func (s *structs) all() []*APIMessage {
	return slices.Concat(s.roots, s.nested)
}

// add は rpcのrequestまたはresponseを、rpc名の付いた構造体として加える。
func (s *structs) add(rpc string, m *protogen.Message) (*APIMessage, error) {
	msg, err := s.newMessage(rpc, m)
	if err != nil {
		return nil, err
	}
	s.roots = append(s.roots, msg)
	return msg, nil
}

// addNested は フィールドの型として使うmessageを加える。
func (s *structs) addNested(m *protogen.Message) error {
	if s.seen[m.Desc.FullName()] {
		return nil
	}
	// 自分自身を含むmessageで無限に繰り返さないように、変換の前に記録する
	s.seen[m.Desc.FullName()] = true

	msg, err := s.newMessage(m.GoIdent.GoName, m)
	if err != nil {
		return err
	}
	s.nested = append(s.nested, msg)
	return nil
}

func (s *structs) newMessage(name string, m *protogen.Message) (*APIMessage, error) {
	// importしたmessage(例: google.protobuf.Timestamp)は、構造体の生成先がない
	if m.Desc.ParentFile().Path() != s.file.Desc.Path() {
		return nil, fmt.Errorf("%s: message in another file is not supported", m.Desc.FullName())
	}

	msg := &APIMessage{GoName: name + s.suffix, DTO: m.GoIdent.GoName}
	for _, f := range m.Fields {
		t, err := apiGoType(f, s.suffix)
		if err != nil {
			return nil, err
		}
		field := &APIField{Field: newField(f, t), DTOName: f.GoName}
		msg.Fields = append(msg.Fields, field)
		if f.Message != nil {
			field.DTOMessage = f.Message.GoIdent.GoName
			if err := s.addNested(f.Message); err != nil {
				return nil, err
			}
		}
	}
	return msg, nil
}
