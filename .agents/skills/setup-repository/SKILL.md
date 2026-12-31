---
name: setup-repository
description: このリポジトリをクローンした直後に、自分のプロジェクトとして使えるようにする。アプリ名の確認、Goのモジュール名と生成器の名前の変更、リモートの付け替え、コードの再生成、READMEとAGENTS.mdの書き換え、動作確認を行う。「新規リポジトリにしたい」「クローンしたので初期設定して」「モジュール名を変えて」と頼まれたときに使う。
---

# クローンした直後のセットアップ

上から順に進める。失敗したら止まり、出力をユーザーに見せる。

## 1. 前提を確かめる

```bash
git status --short
git remote -v
go list -m
```

- 未コミットの変更があれば止まり、ユーザーに報告する。
- `origin` が既に新しいリポジトリを指していれば、手順3を飛ばす。
- モジュール名が既に変わっていれば、セットアップは済んでいる。ユーザーに確認する。

## 2. ユーザーに確認する

推測で決めず、次の4つを聞く。アプリ名を最初に聞き、モジュール名の候補はアプリ名から作って示す。

1. アプリ名（例: `shop`）。小文字の英数字とハイフンだけを使う。生成器の名前は `protoc-gen-<アプリ名>` になる
2. 新しいモジュール名（例: `github.com/acme/shop`）
3. 新しいリポジトリのURL。まだなければ、`origin` は後で追加する
4. アプリの概要。何をするアプリかを1〜2文で書く。READMEとAGENTS.mdの冒頭に載せる

リポジトリの作成は外部への操作なので、ユーザーに頼まれたときだけ行う。

## 3. リモートを付け替える

元のリポジトリの登録を消し、新しいリポジトリだけを `origin` にする。

```bash
git remote remove origin
git remote add origin <新しいリポジトリのURL>   # URLがあるときだけ
git remote -v
```

クローンで付いてきた元のリポジトリのタグを、手元から消す。残すと、自分のリリースの番号と重なる。

```bash
git tag -l | xargs git tag -d
```

## 4. モジュール名と生成器の名前を変える

```bash
.agents/skills/setup-repository/scripts/rename.sh <アプリ名> <新しいモジュール名>
```

生成器のディレクトリ名、全ファイルのモジュール名と生成器の名前を変え、`make gen` まで行う。最後に「名前を変えた」と出れば成功。

## 5. 動作を確かめる

```bash
make db/up
golangci-lint run ./...
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/' go test ./...
```

3306番が使われていて `make db/up` が失敗したら、使っているコンテナをユーザーに伝える。勝手に止めない。

## 6. READMEとAGENTS.mdを書き換える

URLがまだなければ、`<新しいリポジトリのURL>` を書かない。

```bash
.agents/skills/setup-repository/scripts/rewrite-docs.sh <アプリ名> <新しいリポジトリのURL> <<'TEXT'
<アプリの概要>
TEXT
git diff README.md AGENTS.md
```

`<!-- template:名前 -->` で囲んだ部分を、`templates/名前.md` に入れ替える。失敗したときは、元のファイルを変えない。

- 差分をユーザーに見せ、内容を確認してもらう。
- 目印の外にある説明は、クローンした後も正しいので変えない。
- 決まっていない運用のルールを、推測で `AGENTS.md` に書かない。空の見出しも作らない。ルールは、決まったときに足す。

このskillは役目を終えるので、`.agents/skills/setup-repository` を消す。

## 7. コミットする

`git status --short` と `git diff --stat` を見せ、コミットとpushの許可をそれぞれもらってから実行する。

コミットは1つにまとめ、メッセージを次の形にする。

```
chore: Setup for protoc-gen-<アプリ名>
```

最後に、次のことを伝える。

- 最初の機能は、`add-feature` のskillで足せる。
- 見本の `User` は、最初の機能を足した後に消せる。手順は `add-feature` にある。
