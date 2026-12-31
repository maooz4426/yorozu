package handler

import (
	"testing"

	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/core"
)

func TestConvert(t *testing.T) {
	scalar := &core.APIField{Field: core.Field{GoName: "ItemID"}, DTOName: "ItemId"}
	message := &core.APIField{Field: core.Field{GoName: "Item"}, DTOName: "Item", DTOMessage: "Item"}
	scalars := &core.APIField{Field: core.Field{GoName: "Tags", Repeated: true}, DTOName: "Tags"}
	messages := &core.APIField{Field: core.Field{GoName: "Items", Repeated: true}, DTOName: "Items", DTOMessage: "Item"}

	tests := []struct {
		name    string
		convert func(*core.APIField) string
		in      *core.APIField
		want    string
	}{
		{"正常: スカラーをInputに変換", toInput, scalar, "m.ItemId"},
		{"正常: スカラーをdtoに変換", fromOutput, scalar, "o.ItemID"},
		{"正常: messageをInputに変換", toInput, message, "toItemInput(m.Item)"},
		{"正常: messageをdtoに変換", fromOutput, message, "fromItemOutput(o.Item)"},
		{"正常: repeatedのスカラーをInputに変換", toInput, scalars, "m.Tags"},
		{"正常: repeatedのmessageをInputに変換", toInput, messages, "convertSlice(m.Items, toItemInput)"},
		{"正常: repeatedのmessageをdtoに変換", fromOutput, messages, "convertSlice(o.Items, fromItemOutput)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.convert(tt.in); got != tt.want {
				t.Errorf("got: %q, want: %q", got, tt.want)
			}
		})
	}
}
