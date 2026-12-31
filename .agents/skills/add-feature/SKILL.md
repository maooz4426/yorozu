---
name: add-feature
description: protoからentityやAPIを追加し、usecaseを実装してcurlで動くところまで進める。既存のAPIへのrpcの追加や、見本のUserの削除にも使う。「APIを追加して」「テーブルを追加して」「entityを作って」「Userを消して」と頼まれたときに使う。
---

# entityとAPIの追加

例として `Item` を足す。ファイル名はsnake_case、message名はPascalCaseにする。

## 1. 仕様を決める

次のことが分からなければ、ユーザーに確認する。

- entity: カラム、主キー、一意にするカラム、NULLを許すカラム
- API: rpcの一覧と、requestとresponseの内容

DBに保存しないAPIなら、手順2のentityは要らない。APIで使わないテーブルなら、手順3と5は要らない。

## 2. entityのprotoを書く

`proto/entity/item.proto`:

```proto
syntax = "proto3";

package entity;

import "options/entity.proto";

option go_package = "out/entity";

message Item {
  // 商品ID
  string id = 1 [(options.entity.field) = {
    schema: {pk: true, type: "CHAR(36)"}
  }];
  // 商品名
  string name = 2;
}
```

- 主キーが必須。複数のフィールドに `pk: true` を付けると、複合主キーになる。
- 使えるのはスカラー型だけ。`repeated`、enum、message、mapは使えない。
- `optional` を付けると、カラムがNULLを許す。
- `string` は `VARCHAR(255)` になる。変えるときは `type` で指定する。
- 1カラムのインデックスは `unique: true` か `index: true`、複合インデックスはmessageのオプションで付ける。書き方は `proto/options/entity.proto` を見る。

## 3. APIのprotoを書く

`proto/rpc/api/item.proto`:

```proto
syntax = "proto3";

package rpc.api;

option go_package = "<go list -mの結果>/pkg/pb/rpc/api;apipb";

service ItemService {
  rpc GetItem(GetItemRequest) returns (GetItemResponse);
}

message Item {
  string id = 1;
  string name = 2;
}

message GetItemRequest {
  string id = 1;
}

message GetItemResponse {
  Item item = 1;
}
```

- `package` と `go_package` は、既にあるAPIのprotoに合わせる。
- enum、map、oneof、streamingと、別のファイルのmessage（`google.protobuf.Timestamp` を含む）は使えない。
- 更新のrequestで「指定がなければ変えない」項目には、`optional` を付ける。

## 4. 生成する

```bash
make gen
git status --short
```

新しいserviceを足すと、usecaseを実装するまで `internal/di/usecase.gen.go` が `undefined: usecase.NewItemUsecase` でビルドエラーになる。手順5で直る。

entityを足したか変えたときは、マイグレーションファイルも作る。Dockerが要る。

```bash
make db/diff name=create_item
```

名前は、変更の内容が分かるように `<操作>_<対象>` の形にする。`init` や `update` のような名前は使わない。

| 変更 | 名前の例 |
|---|---|
| テーブルを作る | `create_item` |
| カラムを足す、変える、消す | `alter_item_name` |
| テーブルを消す | `drop_item` |

`db/migrations` に増えたSQLを読み、意図しない `DROP` がないか確かめる。カラムの名前を変えると、削除と追加になり、データが消える。SQLを手で直したら、`atlas migrate hash --env versioned` を実行する。適用済みのファイルは変えない。

## 5. usecaseを実装する

`internal/usecase/item_usecase.go` に、生成されたinterface（`item_usecase_interface.gen.go`）の実装を書く。

- コンストラクタの名前は `New<Service名からServiceを除いた名前>Usecase` にする。
- 引数には、`database.TxManager` と使うrepositoryを取る。digが型を見て渡すので、`cmd/server/main.go` は変えない。
- 読み取りは `ReadOnly`、書き込みは `ReadWrite` の中で行う。
- 読んだ値をもとに更新するときは、`SelectByPKForUpdate` で行をロックする。`Update` は全列を書き換える。
- エラーなしで `nil` のOutputを返さない。返す値がなければ、空のOutputを返す。
- `pkg/pb`、connect、`internal/infra` をimportしない。

書き方は、`internal/usecase` にある既存の実装に合わせる。

repository以外の依存（例: 外部APIのクライアント）が増えたら、interfaceをusecaseかdomainに置き、実装を `internal/infra` に書き、`internal/di/container.go` に登録する。

新しい種類のエラーを返すときは、`internal/domain/repository/errors.go` に足し、`internal/handler/errors.go` でconnectのコードに変える。

## 6. テストを書く

`internal/usecase/item_usecase_test.go` に、仮のrepositoryを使ったテストを書く。`TxManager` には、`tx_test.go` の `fakeTxManager` を使う。テーブル駆動にし、ケース名は `正常: ` か `異常: ` で始める。生成物のテストは書かない。

```bash
make db/up
golangci-lint run ./...
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/' go test ./...
```

`internal/di` のテストは、依存の登録忘れとrpcの登録漏れを見つける。

## 7. 動かす

`make db/apply` はローカルのDBを変更し、確認の入力を求める。変更の内容をユーザーに伝え、実行してもらう。

```bash
make db/apply
make server/run
```

別のターミナルで呼ぶ。パスは `/<protoのpackage>.<Service名>/<rpc名>` になる。

```bash
curl -H 'Content-Type: application/json' -d '{"id":"1"}' \
  http://127.0.0.1:8080/rpc.api.ItemService/GetItem
```

## 見本のUserを消す

自分のentityとAPIを、それぞれ1つ以上足した後に行う。protoが1つもないと、`make gen` が失敗する。

1. 手順2の一覧をユーザーに見せ、許可をもらう。見本の `User` を書き換えて自分の機能に使っていれば、消さない。
2. 次の5ファイルだけを消して、生成し直す。`User` の生成物は `make gen` が消す。`user_item.proto` のような自分のファイルを消さないように、ワイルドカードや検索の結果で消さない。

   ```bash
   git rm -q -- \
     proto/entity/user.proto \
     proto/rpc/api/user.proto \
     internal/infra/mysql/user_test.go \
     internal/usecase/user_usecase.go \
     internal/usecase/user_usecase_test.go
   make gen
   make db/diff name=drop_user
   ```

   `db/migrations` の古いファイルは消さない。`DROP TABLE` のファイルが増える。

3. 文書に残った `User` の例を、自分のentityとAPIの例に書き換える。curlの例は、実際に呼んで確かめる。

   ```bash
   grep -n -i user README.md AGENTS.md
   ```

4. 手順6のコマンドで確かめる。
5. ローカルのDBに `user` テーブルが残っていれば、次の `make db/apply` で削除される。中のデータも消えるので、先にユーザーへ伝える。

自分で足したentityやAPIを消すときも、一覧のファイル名を読み替えて、同じ手順を使う。
