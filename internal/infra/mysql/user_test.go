package mysql

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"github.com/maooz4426/yorozu/internal/domain/entity"
	"github.com/maooz4426/yorozu/internal/domain/repository"
)

func TestUserRepository(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepository()
	alice := &entity.User{ID: "1", Name: "alice", Email: "alice@example.com"}
	bob := &entity.User{ID: "2", Name: "bob", Email: "bob@example.com"}

	tests := []struct {
		name    string
		run     func(ctx context.Context, tx *sql.Tx) error
		want    entity.UserSlice
		wantErr bool
	}{
		{
			name: "正常: 追加",
			run:  func(ctx context.Context, tx *sql.Tx) error { return repo.Insert(ctx, tx, bob) },
			want: entity.UserSlice{alice, bob},
		},
		{
			name: "正常: 更新",
			run: func(ctx context.Context, tx *sql.Tx) error {
				return repo.Update(ctx, tx, &entity.User{ID: "1", Name: "alice2", Email: "alice2@example.com"})
			},
			want: entity.UserSlice{{ID: "1", Name: "alice2", Email: "alice2@example.com"}},
		},
		{
			name: "正常: 削除",
			run: func(ctx context.Context, tx *sql.Tx) error {
				return repo.Delete(ctx, tx, &entity.UserPK{ID: "1"})
			},
			want: nil,
		},
		{
			name:    "異常: PKが重複",
			run:     func(ctx context.Context, tx *sql.Tx) error { return repo.Insert(ctx, tx, alice) },
			want:    entity.UserSlice{alice},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			tx, err := db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback() }()

			if err := repo.Insert(ctx, tx, alice); err != nil {
				t.Fatal(err)
			}
			if err := tt.run(ctx, tx); (err != nil) != tt.wantErr {
				t.Fatalf("err: %v, wantErr: %v", err, tt.wantErr)
			}
			got, err := repo.SelectAll(ctx, tx)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got: %v, want: %v", got, tt.want)
			}
		})
	}
}

func TestUserRepository_SelectByPK(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepository()
	alice := &entity.User{ID: "1", Name: "alice", Email: "alice@example.com"}

	tests := []struct {
		name    string
		pk      *entity.UserPK
		want    *entity.User
		wantErr error
	}{
		{name: "正常: 行がある", pk: &entity.UserPK{ID: "1"}, want: alice},
		{name: "異常: 行がない", pk: &entity.UserPK{ID: "9"}, wantErr: repository.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			tx, err := db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback() }()

			if err := repo.Insert(ctx, tx, alice); err != nil {
				t.Fatal(err)
			}
			got, err := repo.SelectByPK(ctx, tx, tt.pk)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err: %v, wantErr: %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got: %v, want: %v", got, tt.want)
			}
		})
	}
}
