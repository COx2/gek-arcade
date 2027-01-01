# Template Check

[English](README.md) | 日本語 | [简体中文](README.zh-CN.md)

gek-stack の template のまま作った、arcade の動作確認用のゲームです。効果測定の集計には入れません。

リポジトリのルートで、次のコマンドを使います。Windows では `./arcade` を `.\arcade.cmd` に読み替えてください。

```sh
./arcade run 000-template-check                     # 遊ぶ
./arcade exec 000-template-check go test ./...      # テスト
./arcade build 000-template-check                   # dist/ にインストーラーを作る
```

このゲームのコードの利用条件は、[リポジトリの README](../../README.ja.md) を見てください。インストーラーに入る第三者のライセンス文は、ビルドが `THIRD_PARTY_LICENSES.txt` に集めます。
