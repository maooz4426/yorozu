# AGENTS.md

<!-- template:agents-intro -->
protoからクリーンアーキテクチャのGoコードを生成するリポジトリ。entityのprotoからDBの層を、APIのprotoからusecaseのinterfaceとconnectのhandlerを生成する。人が書くのは、protoとusecaseの実装が中心になる。
<!-- /template:agents-intro -->

## 生成と手書きの区別

次のファイルは生成物なので、直接編集しない。変えたいときは、protoか `cmd/protoc-gen-yorozu/generator` のテンプレートを直し、`make gen` を実行する。

- `*.gen.go`
- `pkg/pb/` の下
- `db/schema/*.sql`

| 元のproto | 生成先 | 内容 |
|---|---|---|
| `proto/entity/*.proto` | `internal/domain/entity` | entityの構造体と主キー |
| | `internal/domain/repository` | repositoryのinterface |
| | `internal/infra/mysql` | repositoryのMySQL実装 |
| | `db/schema` | DDL |
| `proto/rpc/api/*.proto` | `internal/usecase/*_usecase_interface.gen.go` | usecaseのinterface |
| | `internal/usecase/input`、`internal/usecase/output` | usecaseのInputとOutput |
| | `internal/handler` | connectのhandler |
| | `pkg/pb/rpc/api` | dtoとconnectのコード |
| 両方 | `internal/di/*.gen.go` | digへの登録 |

手で書くもの:

- `internal/usecase/*_usecase.go`: usecaseの実装。コンストラクタは `New<Service名からServiceを除いた名前>Usecase` にする（例: `UserService` なら `NewUserUsecase`）。この名前をDIの生成コードが参照する
- `internal/di/container.go`: protoから生成しない依存の登録（例: `TxManager`、外部APIのクライアント）
- `cmd/server/main.go`: サーバーの起動

## 層の依存

クリーンアーキテクチャに従い、依存は次の矢印の向きだけにする。

```mermaid
flowchart LR
  di["di<br>各層をつなぐ"]
  handler["handler<br>APIの入り口"]
  usecase["usecase<br>アプリの処理"]
  infra["infra<br>MySQLの実装"]
  domain["domain<br>entityとrepositoryのinterface"]

  handler --> usecase
  handler -->|エラーの変換| domain
  usecase --> domain
  infra -->|interfaceを実装| domain
  di -.-> handler
  di -.-> usecase
  di -.-> infra
```

- usecaseは、`pkg/pb`、connect、`internal/infra` に依存しない。Input、Output、domainだけを使う
- domainは、ほかの層に依存しない
- digを使うのは `internal/di` だけにする

usecaseは、`database.TxManager` の `ReadOnly` か `ReadWrite` の中でrepositoryを呼ぶ。読んだ値をもとに更新するときは、`SelectByPKForUpdate` で行をロックする。`Update` は全列を書き換える。

エラーは `internal/domain/repository/errors.go` に定義し、`internal/handler/errors.go` でconnectのコードに変える。どちらにも当てはまらないエラーは `internal` になり、詳細はクライアントに返らない。ログに個人情報を残さない。

## コマンド

| コマンド | 内容 |
|---|---|
| `make gen` | すべてのコードを生成し、元のprotoがなくなった古い生成物を消す |
| `make db/up` | MySQLを起動する |
| `make db/apply` | `db/schema` の内容をローカルのDBに反映する。確認の入力が必要 |
| `make server/run` | サーバーを `127.0.0.1:8080` で起動する |

protoかテンプレートを変えたら `make gen` を実行し、生成物も一緒にコミットする。CIは、`make gen` の結果に差分があると失敗する。

変更した後は、次を実行する。

```bash
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/' go test ./...
golangci-lint run ./...
```

`TEST_MYSQL_DSN` がなければ、MySQLにつなぐテストはスキップされる。テストは一時的なDBを作り、終わったら消す。golangci-lintのバージョンは `.github/workflows/ci.yml` に合わせる。

サーバーの設定は、環境変数で変える。

| 環境変数 | 既定値 | 内容 |
|---|---|---|
| `MYSQL_DSN` | `app:app@tcp(127.0.0.1:3306)/app` | サーバーが接続するDB |
| `SERVER_ADDR` | `127.0.0.1:8080` | サーバーが待ち受けるアドレス |

## 今の制限

認証と入力の検証はない。サーバーを公開する前に足す。

## protoの制約

- `proto/entity`: 主キー（`schema: {pk: true}`）が必須。フィールドに使えるのはスカラー型だけで、`repeated`、enum、message、mapは使えない。`optional` を付けると、カラムがNULLを許す
- `proto/rpc/api`: proto3だけを使う。enum、map、oneof、streamingと、別のファイルのmessage（`google.protobuf.Timestamp` を含む）は使えない
- protoのファイルを消したり改名したりしたら、`make gen` を実行する。古い生成物は `cmd/gen-file-remover` が消す。手書きのusecaseとテストは残るので、手で消すか直す
- protoを残したまま `service` をすべて消すか `go_package` を変えたら、`pkg/pb` に残る古いファイルを手で消す
- `proto/entity` のprotoをすべて消したら、`buf.gen.yaml` の `exclude_types` も消す。残すと `make gen` が失敗する
- `proto/options` を変えたら、先に `make gen` を実行し、その後で `cmd/protoc-gen-yorozu/generator` を直す。同時に変えると、生成器がビルドできずに失敗する

使えるオプションは `proto/options/entity.proto` にある。

## コードの書き方

- interfaceを実装する型には、型定義の直後に `var _ I = (*T)(nil)` を書く
- テストはテーブル駆動で書き、ケース名を `正常: ` か `異常: ` で始める。失敗のメッセージは `got: %v, want: %v` か `err: %v, wantErr: %v` の形にする
- 生成物のテストは書かない。生成器の側（`cmd/protoc-gen-yorozu/generator`）にテストを書く
- 生成物はGoやSQLなので、テンプレートには `html/template` ではなく `text/template` を使う

<!-- template:agents-feedback -->
<!-- /template:agents-feedback -->
