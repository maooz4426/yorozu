package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	_ "github.com/go-sql-driver/mysql"

	"github.com/maooz4426/yorozu/internal/di"
)

const (
	// 認証がないので、自分のPCからだけ接続できるアドレスにする
	defaultAddr = "127.0.0.1:8080"
	// compose.yamlのMySQL。ローカル開発専用の値
	defaultDSN = "app:app@tcp(127.0.0.1:3306)/app"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := openDB(ctx, env("MYSQL_DSN", defaultDSN))
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	server, err := di.NewServer(db, logError)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	connecthttp.Mount(mux, server)
	return serve(ctx, &http.Server{
		Addr:              env("SERVER_ADDR", defaultAddr),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	})
}

// logError は rpcのエラーを、クライアントに返さない原因も含めてログに出す。
func logError(next connect.ServerFunc) connect.ServerFunc {
	return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
		err := next(ctx, spec, stream)
		if err != nil {
			slog.ErrorContext(ctx, "rpc failed", "procedure", spec.Procedure, "err", err, "cause", errors.Unwrap(err))
		}
		return err
	}
}

// openDB は DBを開き、接続できることを確かめる。
func openDB(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("connect to MySQL: %w", err)
	}
	return db, nil
}

// serve は ctxが終わるまでサーバーを動かす。終わったら、処理中のリクエストを待ってから止める。
func serve(ctx context.Context, srv *http.Server) error {
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("server started", "addr", srv.Addr)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	slog.Info("server stopping")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
