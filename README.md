<!-- template:readme-intro -->
# yorozu

protoからコードを生成する、GoのAPIサーバーの個人用テンプレートです。
<!-- /template:readme-intro -->

## 必要なもの

- Go（バージョンは `go.mod` を参照）
- DockerとDocker Compose
- [Atlas](https://atlasgo.io/)（DBへのテーブル定義の反映に使う）
- [golangci-lint](https://golangci-lint.run/)

bufやprotocのプラグインは `go tool` で動くので、インストールは要りません。

<!-- template:readme-run -->
## 見本を動かす

```bash
git clone git@github.com:maooz4426/yorozu.git my-app
cd my-app
make db/up
make db/apply     # 変更の内容を確認して適用する
make server/run
```
<!-- /template:readme-run -->

別のターミナルから呼びます。

```bash
api() { curl -H 'Content-Type: application/json' -d "$2" "http://127.0.0.1:8080/rpc.api.UserService/$1"; echo; }

api CreateUser '{"name":"Taro","email":"taro@example.com"}'
api ListUsers '{}'
```

<!-- template:readme-develop -->
## 自分のプロジェクトにする

Claude CodeかCodexで、次のskillを使います。

1. `setup-repository`：Goのモジュール名とリモートを、自分のリポジトリに変えます
2. `add-feature`：protoからentityとAPIを足します。見本の `User` を消す手順もあります

Claude Codeでは `/setup-repository` のように呼び出します。手で進めるときは、`.agents/skills` の `SKILL.md` に書いた手順に従ってください。
<!-- /template:readme-develop -->

## 仕組み

コードはprotoから生成します。生成したファイルは直接編集せず、protoを変えて `make gen` を実行します。

どのprotoから何が生成されるか、各層の役割、開発の決まりは、[AGENTS.md](AGENTS.md) にあります。

## コマンド

| コマンド | 内容 |
|---|---|
| `make gen` | protoからコードを生成する |
| `make db/up` | MySQLを起動する |
| `make db/apply` | テーブル定義をローカルのDBに反映する |
| `make server/run` | サーバーを起動する |
| `go test ./...` | テストを実行する。MySQLにつなぐテストには `TEST_MYSQL_DSN` が要る |

MySQLにつなぐテストも実行するときは、次のようにします。

```bash
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/' go test ./...
```

DBのマイグレーションをファイルで管理するときは、`make db/diff name=<名前>` で作り、`make db/migrate` で適用します。

## リリース

`main` で [セマンティックバージョニング](https://semver.org/lang/ja/) のタグを付けてpushすると、GitHubのReleasesにリリースができます。

`release` のskillを使うと、変更の内容からバージョンを決め、確認の後にタグを付けてpushします。手で進めるときは、次のようにします。

```bash
git switch main && git pull
git tag v0.1.0
git push origin v0.1.0
```

- major: 使い方が変わり、前のバージョンから単純には移れない変更。`0.x.y` の間はminorを上げる
- minor: 機能の追加
- patch: バグの修正、ドキュメント、依存の更新
