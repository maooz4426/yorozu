#!/usr/bin/env bash
# README.mdとAGENTS.mdの、目印で囲んだ部分をひな型に入れ替える。
# 使い方: rewrite-docs.sh <アプリ名> [新しいリポジトリのURL] < アプリの概要

# 失敗したコマンドや、値のない変数があれば、そこで止める
set -euo pipefail

# アプリ名がないか、概要が標準入力から渡されていなければ、使い方を出して止める
if [ $# -lt 1 ] || [ $# -gt 2 ] || [ -t 0 ]; then
  echo "使い方: $0 <アプリ名> [新しいリポジトリのURL] < アプリの概要" >&2
  exit 1
fi
app=$1
url=${2:-}

# URLはREADMEに載るので、トークンやパスワードを含むものは使わない。値は画面にも出さない
if [[ "$url" =~ ^https?://[^/]*@ ]]; then
  echo "URLに認証情報が入っている。https://github.com/acme/shop.git の形で渡す" >&2
  exit 1
fi

# 概要は、引用符などの記号を含んでもよいように、標準入力から読む
summary=$(cat)
if [ -z "$summary" ]; then
  echo "アプリの概要が空" >&2
  exit 1
fi

# どこから呼んでも動くように、リポジトリのルートに移る
cd "$(git rev-parse --show-toplevel)"
templates=.agents/skills/setup-repository/templates
files=(README.md AGENTS.md)

# 結果は一時ディレクトリに作り、終わったら消す
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# perlから読めるように、環境変数にする
export app url summary templates

for f in "${files[@]}"; do
  # 目印がなければ、入れ替えが済んでいるか、ファイルが違う
  if ! grep -q '<!-- template:' "$f"; then
    echo "目印がない: $f" >&2
    exit 1
  fi

  # <!-- template:名前 --> から <!-- /template:名前 --> までを、templates/名前.md に入れ替える
  perl -0pe '
    s{<!-- template:([a-z-]+) -->\n.*?<!-- /template:\1 -->\n}{
      open(my $h, "<", "$ENV{templates}/$1.md") or die "ひな型がない: $1\n";
      my $t = <$h>;
      # URLがまだなければ、URLを使う行を消す
      $t =~ s/^.*\{\{url\}\}.*\n//mg unless $ENV{url};
      # ひな型の欄を埋める
      $t =~ s/\{\{(app|url|summary)\}\}/$ENV{$1}/g;
      $t
    }gse' "$f" > "$tmp/$f"

  # 目印が残っていれば、閉じ忘れなどで入れ替わっていない
  if grep -n '<!-- /\{0,1\}template:' "$tmp/$f"; then
    echo "入れ替えが終わっていない: $f" >&2
    exit 1
  fi
done

# すべて成功してから、元のファイルに書き込む
for f in "${files[@]}"; do
  cat "$tmp/$f" > "$f"
done

echo "書き換えた: ${files[*]}"
