package mysql

import (
	"context"
	"database/sql"
	"errors"

	"{{ modulePath }}/internal/domain/database"
	"{{ modulePath }}/internal/domain/entity"
	"{{ modulePath }}/internal/domain/repository"
)

{{ range .Messages }}{{ $v := lowerFirst .GoName }}
const (
	{{ $v }}SelectAllQuery           = {{ selectAllQuery . | printf "%q" }}
	{{ $v }}SelectByPKQuery          = {{ selectByPKQuery . | printf "%q" }}
	{{ $v }}SelectByPKForUpdateQuery = {{ selectByPKForUpdateQuery . | printf "%q" }}
	{{ $v }}InsertQuery              = {{ insertQuery . | printf "%q" }}
{{- if .NonPKFields }}
	{{ $v }}UpdateQuery              = {{ updateQuery . | printf "%q" }}
{{- end }}
	{{ $v }}DeleteQuery              = {{ deleteQuery . | printf "%q" }}
)

type {{ $v }}Repository struct{}

var _ repository.{{ .GoName }}Repository = (*{{ $v }}Repository)(nil)

func New{{ .GoName }}Repository() repository.{{ .GoName }}Repository {
	return &{{ $v }}Repository{}
}

func (r *{{ $v }}Repository) SelectAll(ctx context.Context, tx database.ROTx) (entity.{{ .GoName }}Slice, error) {
	rows, err := tx.QueryContext(ctx, {{ $v }}SelectAllQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result entity.{{ .GoName }}Slice
	for rows.Next() {
		row := &entity.{{ .GoName }}{}
		if err := rows.Scan({{ args "&row" .Fields }}); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *{{ $v }}Repository) SelectByPK(ctx context.Context, tx database.ROTx, pk *entity.{{ .GoName }}PK) (*entity.{{ .GoName }}, error) {
	return r.selectOne(ctx, tx, {{ $v }}SelectByPKQuery, pk)
}

func (r *{{ $v }}Repository) SelectByPKForUpdate(ctx context.Context, tx database.RWTx, pk *entity.{{ .GoName }}PK) (*entity.{{ .GoName }}, error) {
	return r.selectOne(ctx, tx, {{ $v }}SelectByPKForUpdateQuery, pk)
}

func (r *{{ $v }}Repository) selectOne(ctx context.Context, tx database.ROTx, query string, pk *entity.{{ .GoName }}PK) (*entity.{{ .GoName }}, error) {
	row := &entity.{{ .GoName }}{}
	err := tx.QueryRowContext(ctx, query, {{ args "pk" .PKFields }}).Scan({{ args "&row" .Fields }})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (r *{{ $v }}Repository) Insert(ctx context.Context, tx database.RWTx, row *entity.{{ .GoName }}) error {
	_, err := tx.ExecContext(ctx, {{ $v }}InsertQuery, {{ args "row" .Fields }})
	return toRepositoryError(err)
}
{{ if .NonPKFields }}
func (r *{{ $v }}Repository) Update(ctx context.Context, tx database.RWTx, row *entity.{{ .GoName }}) error {
	_, err := tx.ExecContext(ctx, {{ $v }}UpdateQuery, {{ args "row" .NonPKFields }}, {{ args "row" .PKFields }})
	return toRepositoryError(err)
}
{{ end }}
func (r *{{ $v }}Repository) Delete(ctx context.Context, tx database.RWTx, pk *entity.{{ .GoName }}PK) error {
	_, err := tx.ExecContext(ctx, {{ $v }}DeleteQuery, {{ args "pk" .PKFields }})
	return err
}
{{ end }}
