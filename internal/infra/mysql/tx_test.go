package mysql

import (
	"context"
	"errors"
	"testing"

	"github.com/maooz4426/yorozu/internal/domain/database"
)

// 見本のentityを消しても動くように、テスト専用のテーブルを使う
const (
	createTxTestTable = "CREATE TABLE tx_test (id INT PRIMARY KEY)"
	insertTxTestRow   = "INSERT INTO tx_test (id) VALUES (1)"
	countTxTestRows   = "SELECT COUNT(*) FROM tx_test"
)

func TestTxManager_ReadWrite(t *testing.T) {
	errTest := errors.New("test")
	tests := []struct {
		name      string
		after     func() error // 行を追加した後に行う処理
		wantErr   error
		wantPanic bool
		wantRows  int
	}{
		{name: "正常: コミットする", after: func() error { return nil }, wantRows: 1},
		{name: "異常: エラーならロールバックする", after: func() error { return errTest }, wantErr: errTest},
		{name: "異常: panicならロールバックし、panicを伝える", after: func() error { panic("test") }, wantPanic: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			db := newTestDB(t)
			execTestDB(t, db, createTxTestTable)

			var err error
			panicked := func() (panicked bool) {
				defer func() { panicked = recover() != nil }()
				err = NewTxManager(db).ReadWrite(ctx, func(ctx context.Context, tx database.RWTx) error {
					if _, err := tx.ExecContext(ctx, insertTxTestRow); err != nil {
						return err
					}
					return tt.after()
				})
				return false
			}()
			if panicked != tt.wantPanic {
				t.Fatalf("panicked: %v, wantPanic: %v", panicked, tt.wantPanic)
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err: %v, wantErr: %v", err, tt.wantErr)
			}

			var rows int
			if err := db.QueryRowContext(ctx, countTxTestRows).Scan(&rows); err != nil {
				t.Fatal(err)
			}
			if rows != tt.wantRows {
				t.Errorf("got: %v, want: %v", rows, tt.wantRows)
			}
			// トランザクションが残ると、接続が使われたままになる
			if n := db.Stats().InUse; n != 0 {
				t.Errorf("got: %v, want: 0", n)
			}
		})
	}
}

func TestTxManager_ReadOnly(t *testing.T) {
	db := newTestDB(t)
	execTestDB(t, db, createTxTestTable)
	tests := []struct {
		name    string
		run     func(ctx context.Context, tx database.ROTx) error
		wantErr bool
	}{
		{
			name: "正常: 読み取り",
			run: func(ctx context.Context, tx database.ROTx) error {
				var rows int
				return tx.QueryRowContext(ctx, countTxTestRows).Scan(&rows)
			},
		},
		{
			name: "異常: 書き込み",
			run: func(ctx context.Context, tx database.ROTx) error {
				_, err := tx.(database.RWTx).ExecContext(ctx, insertTxTestRow)
				return err
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewTxManager(db).ReadOnly(context.Background(), tt.run)
			if (err != nil) != tt.wantErr {
				t.Errorf("err: %v, wantErr: %v", err, tt.wantErr)
			}
		})
	}
}
