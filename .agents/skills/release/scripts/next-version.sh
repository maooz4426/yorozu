#!/usr/bin/env bash
# 前のリリースからのコミットを調べ、次のバージョンの候補を出す。タグは付けない。
# 使い方: next-version.sh

# 失敗したコマンドや、値のない変数があれば、そこで止める
set -euo pipefail

# リリースするのは、originのmainの最新のコミットだけにする
git fetch -q origin main
target=$(git rev-parse FETCH_HEAD)

# 手元には別のリポジトリのタグが残ることがあるので、originのタグだけを見る
latest=$(git ls-remote --tags --refs --sort=-v:refname origin 'v*' |
  sed 's#.*refs/tags/##' | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | head -n 1 || true)

echo "対象のコミット: $(git log -1 --format='%h %s' "$target")"

# 最初のリリースは、番号を計算せずにv0.1.0にする
if [ -z "$latest" ]; then
  echo "前のバージョン: なし"
  echo "次の候補: v0.1.0（最初のリリース）"
  exit 0
fi

# 手元のタグを変えずに、前のリリースのコミットを取る
git fetch -q --no-tags origin "refs/tags/$latest"
base=$(git rev-parse 'FETCH_HEAD^{commit}')

echo "前のバージョン: $latest"
if [ "$base" = "$target" ]; then
  echo "前のリリースから変更がない" >&2
  exit 1
fi
echo "変更:"
git log --format='  %h %s' "$base..$target"

# Conventional Commitsの種類から、上げる場所を決める
subjects=$(git log --format=%s "$base..$target")
bodies=$(git log --format=%b "$base..$target")
if grep -qE '^[a-z]+(\([^)]*\))?!:' <<<"$subjects" || grep -qE '^BREAKING[ -]CHANGE:' <<<"$bodies"; then
  bump=major
elif grep -qE '^feat(\([^)]*\))?:' <<<"$subjects"; then
  bump=minor
else
  bump=patch
fi

IFS=. read -r major minor patch <<<"${latest#v}"
# 0.x.yの間は、使い方が変わる変更でもminorを上げる。v1.0.0にするかは、人が決める
if [ "$bump" = major ] && [ "$major" -eq 0 ]; then
  bump=minor
fi
case "$bump" in
  major) next="v$((major + 1)).0.0" ;;
  minor) next="v$major.$((minor + 1)).0" ;;
  patch) next="v$major.$minor.$((patch + 1))" ;;
esac
echo "次の候補: $next（$bump）"
