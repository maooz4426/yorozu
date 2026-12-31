package mysql

import (
	"context"
	"database/sql"

	"github.com/maooz4426/yorozu/internal/domain/database"
)

type txManager struct {
	db *sql.DB
}

var _ database.TxManager = (*txManager)(nil)

// NewTxManager は MySQLのトランザクションを使うTxManagerを返す。
func NewTxManager(db *sql.DB) database.TxManager {
	return &txManager{db: db}
}

func (m *txManager) ReadOnly(ctx context.Context, fn func(ctx context.Context, tx database.ROTx) error) error {
	return m.run(ctx, &sql.TxOptions{ReadOnly: true}, func(tx *sql.Tx) error { return fn(ctx, tx) })
}

func (m *txManager) ReadWrite(ctx context.Context, fn func(ctx context.Context, tx database.RWTx) error) error {
	return m.run(ctx, nil, func(tx *sql.Tx) error { return fn(ctx, tx) })
}

func (m *txManager) run(ctx context.Context, opts *sql.TxOptions, fn func(tx *sql.Tx) error) error {
	tx, err := m.db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	// panicのときもロールバックする。コミットした後は何も起きない
	defer func() { _ = tx.Rollback() }()

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
