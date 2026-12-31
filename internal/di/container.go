// Package di は digを使って各層をつなぐ。
package di

import (
	"database/sql"

	"connectrpc.com/connect/v2"
	"go.uber.org/dig"

	"github.com/maooz4426/yorozu/internal/infra/mysql"
)

// NewServer は 各層をつなぎ、全serviceを登録したサーバーを返す。
func NewServer(db *sql.DB, interceptors ...connect.ServerInterceptor) (*connect.Server, error) {
	c := dig.New()
	server := connect.NewServer(interceptors...)

	// protoから生成しないものは、ここに足す
	if err := provideAll(c,
		func() *sql.DB { return db },
		func() *connect.Server { return server },
		mysql.NewTxManager,
	); err != nil {
		return nil, err
	}
	if err := provideRepositories(c); err != nil {
		return nil, err
	}
	if err := provideUsecases(c); err != nil {
		return nil, err
	}
	if err := provideHandlers(c); err != nil {
		return nil, err
	}
	if err := registerHandlers(c); err != nil {
		return nil, err
	}
	return server, nil
}

// provideAll は コンストラクタをすべて登録する。生成したコードからも使う。
func provideAll(c *dig.Container, constructors ...any) error {
	for _, constructor := range constructors {
		if err := c.Provide(constructor); err != nil {
			return err
		}
	}
	return nil
}

// invokeAll は 関数の引数をコンテナから渡し、すべて実行する。生成したコードから使う。
func invokeAll(c *dig.Container, functions ...any) error {
	for _, function := range functions {
		if err := c.Invoke(function); err != nil {
			return err
		}
	}
	return nil
}
