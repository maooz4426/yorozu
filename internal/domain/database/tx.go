package database

import (
	"context"
	"database/sql"
)

// ROTx は 読み取りだけができるトランザクション。
type ROTx interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// RWTx は 読み取りと書き込みができるトランザクション。
type RWTx interface {
	ROTx
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

var _ RWTx = (*sql.Tx)(nil)

// TxManager は トランザクションの中でfnを実行する。
// fnがエラーを返すかpanicしたらロールバックし、それ以外はコミットする。
type TxManager interface {
	ReadOnly(ctx context.Context, fn func(ctx context.Context, tx ROTx) error) error
	ReadWrite(ctx context.Context, fn func(ctx context.Context, tx RWTx) error) error
}
