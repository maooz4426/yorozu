package core

import "testing"

func TestToSnakeCase(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "正常: 1単語", in: "User", want: "user"},
		{name: "正常: 2単語", in: "UserItem", want: "user_item"},
		{name: "正常: 先頭が略語", in: "HTTPLog", want: "http_log"},
		{name: "正常: 末尾が略語", in: "UserID", want: "user_id"},
		{name: "正常: 数字を含む", in: "Item2Log", want: "item2_log"},
		{name: "正常: 空文字", in: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToSnakeCase(tt.in); got != tt.want {
				t.Errorf("got: %q, want: %q", got, tt.want)
			}
		})
	}
}
