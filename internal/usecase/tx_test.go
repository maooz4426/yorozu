package usecase

import (
	"context"

	"github.com/maooz4426/yorozu/internal/domain/database"
)

// fakeTxManager は トランザクションを使わずにfnを実行する。
type fakeTxManager struct{}

var _ database.TxManager = fakeTxManager{}

func (fakeTxManager) ReadOnly(ctx context.Context, fn func(ctx context.Context, tx database.ROTx) error) error {
	return fn(ctx, nil)
}

func (fakeTxManager) ReadWrite(ctx context.Context, fn func(ctx context.Context, tx database.RWTx) error) error {
	return fn(ctx, nil)
}
