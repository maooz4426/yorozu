package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/maooz4426/yorozu/internal/domain/database"
	"github.com/maooz4426/yorozu/internal/domain/entity"
	"github.com/maooz4426/yorozu/internal/domain/repository"
	"github.com/maooz4426/yorozu/internal/usecase/input"
	"github.com/maooz4426/yorozu/internal/usecase/output"
)

// fakeUserRepository は IDごとの行をメモリに持つ。使わないメソッドは埋め込んだinterfaceに任せる。
type fakeUserRepository struct {
	repository.UserRepository
	rows map[string]entity.User
}

var _ repository.UserRepository = (*fakeUserRepository)(nil)

func (r *fakeUserRepository) SelectByPKForUpdate(_ context.Context, _ database.RWTx, pk *entity.UserPK) (*entity.User, error) {
	row, ok := r.rows[pk.ID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return &row, nil
}

func (r *fakeUserRepository) Insert(_ context.Context, _ database.RWTx, row *entity.User) error {
	r.rows[row.ID] = *row
	return nil
}

func (r *fakeUserRepository) Update(_ context.Context, _ database.RWTx, row *entity.User) error {
	r.rows[row.ID] = *row
	return nil
}

func TestUserUsecase_CreateUser(t *testing.T) {
	alice := &input.CreateUserInput{Name: "alice", Email: "alice@example.com"}
	bob := &input.CreateUserInput{Name: "bob", Email: "bob@example.com"}
	tests := []struct {
		name string
		in   []*input.CreateUserInput
	}{
		{"正常: 1人", []*input.CreateUserInput{alice}},
		{"正常: 2人は別のIDになる", []*input.CreateUserInput{alice, bob}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepository{rows: map[string]entity.User{}}
			uc := NewUserUsecase(fakeTxManager{}, repo)

			want := map[string]entity.User{}
			for _, in := range tt.in {
				out, err := uc.CreateUser(context.Background(), in)
				if err != nil {
					t.Fatal(err)
				}
				id := out.User.ID
				if len(id) != 36 {
					t.Errorf("got: %q, want: UUID", id)
				}
				if _, ok := want[id]; ok {
					t.Errorf("duplicate ID: %q", id)
				}
				want[id] = entity.User{ID: id, Name: in.Name, Email: in.Email}
			}
			if !reflect.DeepEqual(repo.rows, want) {
				t.Errorf("got: %v, want: %v", repo.rows, want)
			}
		})
	}
}

func TestUserUsecase_UpdateUser(t *testing.T) {
	name, email, empty := "alice2", "alice2@example.com", ""
	tests := []struct {
		name    string
		in      *input.UpdateUserInput
		want    *output.UserOutput
		wantErr error
	}{
		{
			name: "正常: すべて変更",
			in:   &input.UpdateUserInput{ID: "1", Name: &name, Email: &email},
			want: &output.UserOutput{ID: "1", Name: name, Email: email},
		},
		{
			name: "正常: 指定がない項目は変更しない",
			in:   &input.UpdateUserInput{ID: "1", Name: &name},
			want: &output.UserOutput{ID: "1", Name: name, Email: "alice@example.com"},
		},
		{
			name: "正常: 空文字は指定ありとして扱う",
			in:   &input.UpdateUserInput{ID: "1", Name: &empty},
			want: &output.UserOutput{ID: "1", Name: "", Email: "alice@example.com"},
		},
		{
			name:    "異常: 行がない",
			in:      &input.UpdateUserInput{ID: "9", Name: &name},
			wantErr: repository.ErrNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepository{rows: map[string]entity.User{
				"1": {ID: "1", Name: "alice", Email: "alice@example.com"},
			}}
			out, err := NewUserUsecase(fakeTxManager{}, repo).UpdateUser(context.Background(), tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err: %v, wantErr: %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if !reflect.DeepEqual(out.User, tt.want) {
				t.Errorf("got: %v, want: %v", out.User, tt.want)
			}
			if got := repo.rows["1"]; got != entity.User(*tt.want) {
				t.Errorf("got: %v, want: %v", got, *tt.want)
			}
		})
	}
}
