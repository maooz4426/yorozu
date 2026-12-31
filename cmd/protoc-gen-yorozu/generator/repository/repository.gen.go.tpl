package repository

import (
	"context"

	"{{ modulePath }}/internal/domain/database"
	"{{ modulePath }}/internal/domain/entity"
)

{{ range .Messages }}
type {{ .GoName }}Repository interface {
	SelectAll(ctx context.Context, tx database.ROTx) (entity.{{ .GoName }}Slice, error)
	// SelectByPK は 行がなければErrNotFoundを返す。
	SelectByPK(ctx context.Context, tx database.ROTx, pk *entity.{{ .GoName }}PK) (*entity.{{ .GoName }}, error)
	// SelectByPKForUpdate は 行をロックして取得する。ロックはトランザクションの終わりまで続く。
	// 行がなければErrNotFoundを返す。
	SelectByPKForUpdate(ctx context.Context, tx database.RWTx, pk *entity.{{ .GoName }}PK) (*entity.{{ .GoName }}, error)
	// Insert は PRIMARY KEYかUNIQUE KEYが重複していればErrAlreadyExistsを返す。
	Insert(ctx context.Context, tx database.RWTx, row *entity.{{ .GoName }}) error
{{- if .NonPKFields }}
	// Update は UNIQUE KEYが重複していればErrAlreadyExistsを返す。
	Update(ctx context.Context, tx database.RWTx, row *entity.{{ .GoName }}) error
{{- end }}
	Delete(ctx context.Context, tx database.RWTx, pk *entity.{{ .GoName }}PK) error
}
{{ end }}
