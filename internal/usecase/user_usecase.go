package usecase

import (
	"context"
	"uuid"

	"github.com/maooz4426/yorozu/internal/domain/database"
	"github.com/maooz4426/yorozu/internal/domain/entity"
	"github.com/maooz4426/yorozu/internal/domain/repository"
	"github.com/maooz4426/yorozu/internal/usecase/input"
	"github.com/maooz4426/yorozu/internal/usecase/output"
)

type userUsecase struct {
	tx    database.TxManager
	users repository.UserRepository
}

var _ UserUsecase = (*userUsecase)(nil)

// NewUserUsecase は UserUsecaseの実装を返す。
func NewUserUsecase(tx database.TxManager, users repository.UserRepository) UserUsecase {
	return &userUsecase{tx: tx, users: users}
}

func (u *userUsecase) GetUser(ctx context.Context, in *input.GetUserInput) (*output.GetUserOutput, error) {
	var user *entity.User
	err := u.tx.ReadOnly(ctx, func(ctx context.Context, tx database.ROTx) error {
		var err error
		user, err = u.users.SelectByPK(ctx, tx, &entity.UserPK{ID: in.ID})
		return err
	})
	if err != nil {
		return nil, err
	}
	return &output.GetUserOutput{User: toUserOutput(user)}, nil
}

func (u *userUsecase) ListUsers(ctx context.Context, _ *input.ListUsersInput) (*output.ListUsersOutput, error) {
	var users entity.UserSlice
	err := u.tx.ReadOnly(ctx, func(ctx context.Context, tx database.ROTx) error {
		var err error
		users, err = u.users.SelectAll(ctx, tx)
		return err
	})
	if err != nil {
		return nil, err
	}

	out := &output.ListUsersOutput{Users: make([]*output.UserOutput, 0, len(users))}
	for _, user := range users {
		out.Users = append(out.Users, toUserOutput(user))
	}
	return out, nil
}

func (u *userUsecase) CreateUser(ctx context.Context, in *input.CreateUserInput) (*output.CreateUserOutput, error) {
	user := &entity.User{ID: uuid.New().String(), Name: in.Name, Email: in.Email}
	err := u.tx.ReadWrite(ctx, func(ctx context.Context, tx database.RWTx) error {
		return u.users.Insert(ctx, tx, user)
	})
	if err != nil {
		return nil, err
	}
	return &output.CreateUserOutput{User: toUserOutput(user)}, nil
}

func (u *userUsecase) UpdateUser(ctx context.Context, in *input.UpdateUserInput) (*output.UpdateUserOutput, error) {
	var user *entity.User
	err := u.tx.ReadWrite(ctx, func(ctx context.Context, tx database.RWTx) error {
		var err error
		// 同時に更新されても変更が消えないように、行をロックする
		user, err = u.users.SelectByPKForUpdate(ctx, tx, &entity.UserPK{ID: in.ID})
		if err != nil {
			return err
		}
		// Updateは全列を書き換えるので、指定された項目だけを変えてから渡す
		if in.Name != nil {
			user.Name = *in.Name
		}
		if in.Email != nil {
			user.Email = *in.Email
		}
		return u.users.Update(ctx, tx, user)
	})
	if err != nil {
		return nil, err
	}
	return &output.UpdateUserOutput{User: toUserOutput(user)}, nil
}

func (u *userUsecase) DeleteUser(ctx context.Context, in *input.DeleteUserInput) (*output.DeleteUserOutput, error) {
	err := u.tx.ReadWrite(ctx, func(ctx context.Context, tx database.RWTx) error {
		return u.users.Delete(ctx, tx, &entity.UserPK{ID: in.ID})
	})
	if err != nil {
		return nil, err
	}
	return &output.DeleteUserOutput{}, nil
}

func toUserOutput(user *entity.User) *output.UserOutput {
	return &output.UserOutput{ID: user.ID, Name: user.Name, Email: user.Email}
}
