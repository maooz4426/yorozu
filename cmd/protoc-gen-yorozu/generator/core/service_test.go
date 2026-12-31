package core

import (
	"reflect"
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// newTestAPIFile は GetItem(Req) returns (Res) を持つファイルを作る。
// reqにReqのフィールド、rpcにGetItemの追加の設定を、textprotoで渡す。
func newTestAPIFile(t *testing.T, req, rpc string) *protogen.File {
	t.Helper()

	const path = "rpc/api/item.proto"
	src := `
name: "` + path + `" package: "rpc.api" syntax: "proto3"
dependency: "other.proto"
options { go_package: "example.com/rpc/api;apipb" }
service { name: "ItemService" method { name: "GetItem" input_type: ".rpc.api.Req" output_type: ".rpc.api.Res" ` + rpc + ` } }
message_type { name: "Req" ` + req + ` }
message_type { name: "Res" field { name: "item" number: 1 label: LABEL_OPTIONAL type: TYPE_MESSAGE type_name: ".rpc.api.Item" } }
message_type { name: "Item"
  field { name: "item_id" number: 1 label: LABEL_OPTIONAL type: TYPE_STRING }
  field { name: "children" number: 2 label: LABEL_REPEATED type: TYPE_MESSAGE type_name: ".rpc.api.Item" }
}
message_type { name: "Unused" }`

	file, other := &descriptorpb.FileDescriptorProto{}, &descriptorpb.FileDescriptorProto{}
	if err := prototext.Unmarshal([]byte(src), file); err != nil {
		t.Fatal(err)
	}
	if err := prototext.Unmarshal([]byte(`
name: "other.proto" package: "other" syntax: "proto3"
options { go_package: "example.com/other" }
message_type { name: "Other" }`), other); err != nil {
		t.Fatal(err)
	}
	p, err := protogen.Options{}.New(&pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{path},
		ProtoFile:      []*descriptorpb.FileDescriptorProto{other, file},
		Parameter:      proto.String(""),
	})
	if err != nil {
		t.Fatal(err)
	}
	return p.FilesByPath[path]
}

// describe は messageを「名前{フィールド 型; ...}」の形にする。
func describe(messages []*APIMessage) []string {
	var result []string
	for _, m := range messages {
		var fields []string
		for _, f := range m.Fields {
			fields = append(fields, f.GoName+" "+f.GoType)
		}
		result = append(result, m.GoName+"{"+strings.Join(fields, "; ")+"}")
	}
	return result
}

func TestNewFile_API(t *testing.T) {
	tests := []struct {
		name       string
		req        string
		rpc        string
		wantInputs []string
		wantErr    string // 空ならエラーなし
	}{
		{
			name:       "正常: フィールドなし",
			wantInputs: []string{"GetItemInput{}"},
		},
		{
			name:       "正常: スカラー",
			req:        `field { name: "item_id" number: 1 label: LABEL_OPTIONAL type: TYPE_STRING }`,
			wantInputs: []string{"GetItemInput{ItemID string}"},
		},
		{
			name: "正常: optional",
			req: `field { name: "name" number: 1 label: LABEL_OPTIONAL type: TYPE_STRING proto3_optional: true oneof_index: 0 }
field { name: "raw" number: 2 label: LABEL_OPTIONAL type: TYPE_BYTES proto3_optional: true oneof_index: 1 }
oneof_decl { name: "_name" } oneof_decl { name: "_raw" }`,
			wantInputs: []string{"GetItemInput{Name *string; Raw []byte}"},
		},
		{
			name: "正常: repeated",
			req: `field { name: "tags" number: 1 label: LABEL_REPEATED type: TYPE_STRING }
field { name: "items" number: 2 label: LABEL_REPEATED type: TYPE_MESSAGE type_name: ".rpc.api.Item" }`,
			wantInputs: []string{"GetItemInput{Tags []string; Items []*ItemInput}", "ItemInput{ItemID string; Children []*ItemInput}"},
		},
		{
			name:    "異常: oneof",
			req:     `field { name: "a" number: 1 label: LABEL_OPTIONAL type: TYPE_STRING oneof_index: 0 } oneof_decl { name: "kind" }`,
			wantErr: "rpc.api.Req.a: oneof is not supported",
		},
		{
			name:    "異常: 別のファイルのmessage",
			req:     `field { name: "other" number: 1 label: LABEL_OPTIONAL type: TYPE_MESSAGE type_name: ".other.Other" }`,
			wantErr: "other.Other: message in another file is not supported",
		},
		{
			name:    "異常: streaming",
			rpc:     "server_streaming: true",
			wantErr: "rpc.api.ItemService.GetItem: streaming is not supported",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewFile(newTestAPIFile(t, tt.req, tt.rpc))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err: %v, wantErr: %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}

			service := got.Services[0]
			if service.Usecase != "ItemUsecase" {
				t.Errorf("got: %q, want: %q", service.Usecase, "ItemUsecase")
			}
			if m := service.Methods[0]; m.Input != got.Inputs[0] || m.Output != got.Outputs[0] {
				t.Error("Input and Output of GetItem must be the first struct")
			}
			if s := describe(got.Inputs); !reflect.DeepEqual(s, tt.wantInputs) {
				t.Errorf("got: %q, want: %q", s, tt.wantInputs)
			}
			// 使っていないUnusedは入らず、自分自身を含むItemは1回だけ入る
			wantOutputs := []string{"GetItemOutput{Item *ItemOutput}", "ItemOutput{ItemID string; Children []*ItemOutput}"}
			if s := describe(got.Outputs); !reflect.DeepEqual(s, wantOutputs) {
				t.Errorf("got: %q, want: %q", s, wantOutputs)
			}
		})
	}
}
