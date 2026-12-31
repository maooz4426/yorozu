package mysql

import (
	"errors"
	"testing"

	"github.com/go-sql-driver/mysql"

	"github.com/maooz4426/yorozu/internal/domain/repository"
)

func TestToRepositoryError(t *testing.T) {
	duplicate := &mysql.MySQLError{Number: 1062, Message: "Duplicate entry 'alice@example.com' for key 'user.idx_user_email'"}
	tooLong := &mysql.MySQLError{Number: 1406, Message: "Data too long for column 'name' at row 1"}
	other := errors.New("other")
	tests := []struct {
		name string
		err  error
		want error
	}{
		{"正常: エラーなし", nil, nil},
		// ==で比べるので、元のエラーのメッセージが入っていないことも確かめられる
		{"異常: 重複は値を含まないエラーにする", duplicate, repository.ErrAlreadyExists},
		{"異常: MySQLのほかのエラーは変えない", tooLong, tooLong},
		{"異常: MySQL以外のエラーは変えない", other, other},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := toRepositoryError(tt.err); got != tt.want {
				t.Errorf("got: %v, want: %v", got, tt.want)
			}
		})
	}
}
