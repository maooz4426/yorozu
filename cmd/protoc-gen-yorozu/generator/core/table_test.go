package core

import (
	"reflect"
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	optionspb "github.com/maooz4426/yorozu/pkg/pb/options"
)

// newTestFile は id(pk)、name、emailを持つUserと、渡されたインデックスからファイルを作る。
func newTestFile(t *testing.T, indexes []*optionspb.Index) *protogen.File {
	t.Helper()

	field := func(name string, number int32, schema *optionspb.Schema) *descriptorpb.FieldDescriptorProto {
		opts := &descriptorpb.FieldOptions{}
		proto.SetExtension(opts, optionspb.E_Field, &optionspb.Field{Schema: schema})
		return &descriptorpb.FieldDescriptorProto{
			Name:    proto.String(name),
			Number:  proto.Int32(number),
			Label:   descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
			Type:    descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
			Options: opts,
		}
	}
	msgOpts := &descriptorpb.MessageOptions{}
	proto.SetExtension(msgOpts, optionspb.E_Message, &optionspb.Message{Indexes: indexes})

	const path = "entity/user.proto"
	p, err := protogen.Options{}.New(&pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{path},
		ProtoFile: []*descriptorpb.FileDescriptorProto{
			protodesc.ToFileDescriptorProto(descriptorpb.File_google_protobuf_descriptor_proto),
			protodesc.ToFileDescriptorProto(optionspb.File_options_entity_proto),
			{
				Name:       proto.String(path),
				Package:    proto.String("entity"),
				Syntax:     proto.String("proto3"),
				Dependency: []string{"options/entity.proto"},
				Options:    &descriptorpb.FileOptions{GoPackage: proto.String("out/entity")},
				MessageType: []*descriptorpb.DescriptorProto{{
					Name:    proto.String("User"),
					Options: msgOpts,
					Field: []*descriptorpb.FieldDescriptorProto{
						field("id", 1, &optionspb.Schema{Pk: true}),
						field("name", 2, nil),
						field("email", 3, nil),
					},
				}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return p.FilesByPath[path]
}

func TestNewTable_Indexes(t *testing.T) {
	tests := []struct {
		name    string
		indexes []*optionspb.Index
		want    []*Index
		wantErr string // 空ならエラーなし
	}{
		{
			name:    "正常: 複合インデックス",
			indexes: []*optionspb.Index{{Columns: []string{"name", "email"}, Unique: true}},
			want:    []*Index{{Name: "idx_user_name_email", Columns: []string{"name", "email"}, Unique: true}},
		},
		{
			name: "正常: インデックスなし",
		},
		{
			name:    "異常: 存在しない列",
			indexes: []*optionspb.Index{{Columns: []string{"name", "old_email"}}},
			wantErr: `entity.User: index has unknown column "old_email"`,
		},
		{
			name:    "異常: 空の列リスト",
			indexes: []*optionspb.Index{{}},
			wantErr: "entity.User: index requires columns",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := newTestFile(t, tt.indexes)
			got, err := newTable(file, file.Messages[0])
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err: %v, wantErr: %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Indexes, tt.want) {
				t.Errorf("got: %+v, want: %+v", got.Indexes, tt.want)
			}
		})
	}
}
