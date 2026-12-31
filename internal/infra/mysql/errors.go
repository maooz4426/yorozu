package mysql

import (
	"errors"

	"github.com/go-sql-driver/mysql"

	"github.com/maooz4426/yorozu/internal/domain/repository"
)

// duplicateEntry は キーが重複したときのMySQLのエラー番号(ER_DUP_ENTRY)。
const duplicateEntry = 1062

// toRepositoryError は MySQLのエラーをrepositoryのエラーに変える。生成したrepositoryから使う。
// 重複のエラーのメッセージには入力した値が入る。ログに残さないため、元のエラーは持たせない。
func toRepositoryError(err error) error {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == duplicateEntry {
		return repository.ErrAlreadyExists
	}
	return err
}
