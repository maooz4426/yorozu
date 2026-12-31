package di

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	// proto/rpc/apiの全protoを読み込む。handler.gen.goに登録がないprotoも、これで見つけられる
	_ "github.com/maooz4426/yorozu/internal/handler"
)

// TestNewServer は 全serviceの依存がそろい、全rpcが登録されることを確かめる。
// digはつなぎ忘れをビルド時に検出しないので、このテストで検出する。DBには接続しない。
func TestNewServer(t *testing.T) {
	server, err := NewServer(nil)
	if err != nil {
		t.Fatal(err)
	}

	registered := map[string]bool{}
	for spec := range server.Specs() {
		registered[spec.Procedure] = true
	}
	want := apiProcedures()
	if len(want) == 0 {
		t.Fatal("no rpc in proto/rpc/api")
	}
	for _, procedure := range want {
		if !registered[procedure] {
			t.Errorf("%s is not registered. Run make gen", procedure)
		}
	}
}

// apiProcedures は proto/rpc/apiにある全rpcのパスを返す(例: /rpc.api.UserService/GetUser)。
func apiProcedures() []string {
	var procedures []string
	protoregistry.GlobalFiles.RangeFiles(func(file protoreflect.FileDescriptor) bool {
		if !strings.HasPrefix(file.Path(), "rpc/api/") {
			return true
		}
		for i := range file.Services().Len() {
			service := file.Services().Get(i)
			for j := range service.Methods().Len() {
				procedures = append(procedures, "/"+string(service.FullName())+"/"+string(service.Methods().Get(j).Name()))
			}
		}
		return true
	})
	return procedures
}
