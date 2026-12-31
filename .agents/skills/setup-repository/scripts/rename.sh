#!/usr/bin/env bash
# Goのモジュール名と、生成器の名前（protoc-gen-<アプリ名>）を変える。
# 使い方: rename.sh <アプリ名> <新しいモジュール名>

# 失敗したコマンドや、値のない変数があれば、そこで止める
set -euo pipefail

# 引数が2つなければ、使い方を出して止める
if [ $# -ne 2 ]; then
  echo "使い方: $0 <アプリ名> <新しいモジュール名>" >&2
  exit 1
fi
app=$1
new=$2

# アプリ名は、小文字の英数字とハイフンだけを許す
if ! [[ "$app" =~ ^[a-z0-9]+(-[a-z0-9]+)*$ ]]; then
  echo "アプリ名に使えない文字がある: $app" >&2
  exit 1
fi

# protoc-gen-go と protoc-gen-connect-go は、既に使っているプラグインなので避ける
case "$app" in
  go | connect-go)
    echo "既存のプラグインと名前が重なる: $app" >&2
    exit 1
    ;;
esac

# モジュール名は github.com/acme/shop の形だけを許す。URLや空の値は、go.modとimport文を壊す
if ! [[ "$new" =~ ^[A-Za-z0-9._~-]+(/[A-Za-z0-9._~-]+)*$ ]] || [[ "$new" == *.git ]]; then
  echo "モジュール名の形が違う（例: github.com/acme/shop）: $new" >&2
  exit 1
fi

# どこから呼んでも動くように、リポジトリのルートに移る
cd "$(git rev-parse --show-toplevel)"

# 今のモジュール名をgo.modから読む
old=$(go list -m)
# 今の生成器の名前を、cmdの下のディレクトリ名から読む
gen_dirs=(cmd/protoc-gen-*/)
if [ ${#gen_dirs[@]} -ne 1 ] || [ ! -d "${gen_dirs[0]}" ]; then
  echo "生成器のディレクトリが1つに決まらない: ${gen_dirs[*]}" >&2
  exit 1
fi
old_gen=$(basename "${gen_dirs[0]}")
new_gen="protoc-gen-$app"

# このskillは後で消すので、置き換えの対象から外す
exclude=':!.agents/skills/setup-repository'
# pkg/pbは置き換えると壊れるので外し、make genで作り直す
generated=':!pkg/pb'

# 生成器のディレクトリの名前を変える
if [ "$old_gen" != "$new_gen" ]; then
  git mv "cmd/$old_gen" "cmd/$new_gen"
fi

# perlから読めるように、環境変数にする
export old new old_gen new_gen

# 古い名前を含むファイルを探し、モジュール名と生成器の名前を一度に置き換える。
# モジュール名が生成器の名前を含むこともあるので、モジュール名に先に一致させる
git grep -lz -F -e "$old" -e "$old_gen" -- "$exclude" "$generated" |
  xargs -0 perl -pi -e 's/(\Q$ENV{old}\E)|\Q$ENV{old_gen}\E/defined $1 ? $ENV{new} : $ENV{new_gen}/ge'

# 名前が変わるとimport文の並び順も変わるので、整形し直す
gofmt -w cmd internal

# 新しい名前で、すべての生成物を作り直す
make gen

# 古い名前が残っていれば、場所を出して失敗させる。
# 新しい名前が古い名前を含むこともある（例: protoc-gen-shop から protoc-gen-shop-api）ので、新しい名前を除いてから探す
left=$(git grep -n -F "$old_gen" -- "$exclude" |
  perl -ne '$l = $_; s/\Q$ENV{new}\E|\Q$ENV{new_gen}\E//g; print $l if /\Q$ENV{old_gen}\E/' || true)
if [ -n "$left" ]; then
  echo "$left" >&2
  echo "古い名前が残っている" >&2
  exit 1
fi

echo "名前を変えた: モジュール名 $new、生成器 $new_gen"
