## yorozuへのフィードバック

このリポジトリは、[yorozu](https://github.com/maooz4426/yorozu) から作った。生成器、`make` のコマンド、CI、skillなど、yorozu由来の課題や改善案を見つけたら、yorozuにissueを起票する。

1. 関連するissueがないかを調べる。同じ内容があれば起票しない
2. ユーザーに「これyorozuに起票しますか？」と一言で聞く
3. 背景と改善案を短く書いて起票する。このアプリのコードや固有の名前は書かない

```bash
gh issue list -R maooz4426/yorozu --state all --search '<キーワード>'
gh issue create -R maooz4426/yorozu --title '<タイトル>' --body-file <本文のファイル>
```

例:

```markdown
タイトル: entityのprotoでenumを使えるようにする

## 背景
ステータスのような決まった値を持つカラムを、stringで定義している。
決まった値以外も保存できるので、usecaseで毎回確かめる必要がある。

## 改善案
entityのprotoのenumから、Goの型と定数を生成する。
```
