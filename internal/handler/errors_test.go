package handler

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"connectrpc.com/connect/v2"

	"github.com/maooz4426/yorozu/internal/domain/repository"
)

func TestToConnectError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantCode    connect.Code
		wantMessage string
	}{
		{"異常: 行がない", fmt.Errorf("get user: %w", repository.ErrNotFound), connect.CodeNotFound, "not found"},
		{"異常: 重複", fmt.Errorf("create user: %w", repository.ErrAlreadyExists), connect.CodeAlreadyExists, "already exists"},
		{"異常: キャンセル", context.Canceled, connect.CodeCanceled, "canceled"},
		{"異常: タイムアウト", context.DeadlineExceeded, connect.CodeDeadlineExceeded, "deadline exceeded"},
		{"異常: Outputがnil", errNilOutput, connect.CodeInternal, "internal error"},
		{"異常: ほかのエラーは詳細を隠す", errors.New("dial tcp 10.0.0.1:3306"), connect.CodeInternal, "internal error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toConnectError(tt.err)
			var connectErr *connect.Error
			if !errors.As(got, &connectErr) {
				t.Fatalf("got: %T, want: *connect.Error", got)
			}
			if connectErr.Code() != tt.wantCode {
				t.Errorf("got: %v, want: %v", connectErr.Code(), tt.wantCode)
			}
			if connectErr.Message() != tt.wantMessage {
				t.Errorf("got: %q, want: %q", connectErr.Message(), tt.wantMessage)
			}
			if !errors.Is(got, tt.err) {
				t.Errorf("got: %v, want: cause %v", got, tt.err)
			}
		})
	}
}
