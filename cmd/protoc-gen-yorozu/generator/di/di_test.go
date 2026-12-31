package di

import (
	"reflect"
	"testing"

	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/core"
)

func TestConnectImports(t *testing.T) {
	user := &core.File{DTOPackage: "apipb", DTOImportPath: "example.com/pb/api"}
	item := &core.File{DTOPackage: "apipb", DTOImportPath: "example.com/pb/api"}
	admin := &core.File{DTOPackage: "adminpb", DTOImportPath: "example.com/pb/admin"}
	sameName := &core.File{DTOPackage: "apipb", DTOImportPath: "example.com/pb/admin"}
	tests := []struct {
		name string
		in   []*core.File
		want []connectImport
	}{
		{"正常: protoなし", nil, nil},
		{"正常: 同じパッケージは1つにまとめる", []*core.File{user, item}, []connectImport{{"apipbconnect", "example.com/pb/api/apipbconnect"}}},
		{"正常: 別のパッケージ", []*core.File{user, admin}, []connectImport{
			{"apipbconnect", "example.com/pb/api/apipbconnect"},
			{"adminpbconnect", "example.com/pb/admin/adminpbconnect"},
		}},
		{"正常: パッケージ名が同じなら別名に番号を付ける", []*core.File{user, sameName}, []connectImport{
			{"apipbconnect", "example.com/pb/api/apipbconnect"},
			{"apipbconnect2", "example.com/pb/admin/apipbconnect"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := connectImports(tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got: %q, want: %q", got, tt.want)
			}
		})
	}
}
