package handler

import (
	"context"
	"errors"

	"connectrpc.com/connect/v2"

	"github.com/maooz4426/yorozu/internal/domain/repository"
)

// errNilOutput は usecaseがエラーなしでnilを返したことを表す。空のレスポンスを成功として返さないために使う。
var errNilOutput = errors.New("usecase returned nil output")

// toConnectError は usecaseのエラーをconnectのエラーに変える。生成したhandlerから使う。
// 元のエラーはWithCauseで持たせる。クライアントには送られないので、ログに使える。
func toConnectError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return connect.NewError(connect.CodeNotFound, "not found").WithCause(err)
	case errors.Is(err, repository.ErrAlreadyExists):
		return connect.NewError(connect.CodeAlreadyExists, "already exists").WithCause(err)
	case errors.Is(err, context.Canceled):
		return connect.NewError(connect.CodeCanceled, "canceled").WithCause(err)
	case errors.Is(err, context.DeadlineExceeded):
		return connect.NewError(connect.CodeDeadlineExceeded, "deadline exceeded").WithCause(err)
	default:
		return connect.NewError(connect.CodeInternal, "internal error").WithCause(err)
	}
}
