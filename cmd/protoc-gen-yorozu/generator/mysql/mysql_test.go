package mysql

import (
	"testing"

	"github.com/maooz4426/yorozu/cmd/protoc-gen-yorozu/generator/core"
)

func TestQueries(t *testing.T) {
	single := &core.EntityMessage{
		Fields: []*core.EntityField{{Name: "id"}, {Name: "name"}, {Name: "email"}},
		Table:  &core.Table{Name: "user", PrimaryKey: []string{"id"}},
	}
	composite := &core.EntityMessage{
		Fields: []*core.EntityField{{Name: "user_id"}, {Name: "item_id"}, {Name: "count"}},
		Table:  &core.Table{Name: "user_item", PrimaryKey: []string{"user_id", "item_id"}},
	}
	tests := []struct {
		name  string
		query func(*core.EntityMessage) string
		in    *core.EntityMessage
		want  string
	}{
		{"正常: 全件取得", selectAllQuery, single, "SELECT `id`, `name`, `email` FROM `user` ORDER BY `id`"},
		{"正常: PKで取得", selectByPKQuery, single, "SELECT `id`, `name`, `email` FROM `user` WHERE `id` = ?"},
		{"正常: PKで行をロックして取得", selectByPKForUpdateQuery, single, "SELECT `id`, `name`, `email` FROM `user` WHERE `id` = ? FOR UPDATE"},
		{"正常: 追加", insertQuery, single, "INSERT INTO `user` (`id`, `name`, `email`) VALUES (?, ?, ?)"},
		{"正常: 更新", updateQuery, single, "UPDATE `user` SET `name` = ?, `email` = ? WHERE `id` = ?"},
		{"正常: 削除", deleteQuery, single, "DELETE FROM `user` WHERE `id` = ?"},
		{"正常: 複合PKで取得", selectByPKQuery, composite, "SELECT `user_id`, `item_id`, `count` FROM `user_item` WHERE `user_id` = ? AND `item_id` = ?"},
		{"正常: 複合PKで更新", updateQuery, composite, "UPDATE `user_item` SET `count` = ? WHERE `user_id` = ? AND `item_id` = ?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.query(tt.in); got != tt.want {
				t.Errorf("got:  %s\nwant: %s", got, tt.want)
			}
		})
	}
}
