package mysql

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

// newTestDB は テスト専用のデータベースを作り、db/schemaのDDLをすべて適用して返す。
// データベースはテストの終了時に削除する。
// TEST_MYSQL_DSN(例: root:root@tcp(127.0.0.1:3306)/)がなければテストをスキップする。
func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("TEST_MYSQL_DSN is not set")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}

	// 並列に実行しても衝突しないように、毎回違う名前にする
	name := fmt.Sprintf("test_%d_%d", os.Getpid(), time.Now().UnixNano())
	admin := openTestDB(t, cfg)
	execTestDB(t, admin, "CREATE DATABASE "+name)
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP DATABASE " + name); err != nil {
			t.Error(err)
		}
	})

	cfg.DBName = name
	applySchema(t, cfg)
	return openTestDB(t, cfg)
}

// applySchema は db/schemaのDDLをすべて適用する。
func applySchema(t *testing.T, cfg *mysql.Config) {
	t.Helper()
	files, err := filepath.Glob("../../../db/schema/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no DDL in db/schema")
	}

	// 1ファイルに複数のCREATE TABLEが入ることがある
	multi := cfg.Clone()
	multi.MultiStatements = true
	db := openTestDB(t, multi)
	for _, f := range files {
		ddl, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		execTestDB(t, db, string(ddl))
	}
}

func openTestDB(t *testing.T, cfg *mysql.Config) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func execTestDB(t *testing.T, db *sql.DB, query string) {
	t.Helper()
	if _, err := db.Exec(query); err != nil {
		t.Fatal(err)
	}
}
