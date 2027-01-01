# @NAME@

@LINKS@

（どんなゲームかを、ここに 1〜2 行で書く）

リポジトリのルートで、次のコマンドを使います。Windows では `./arcade` を `.\arcade.cmd` に読み替えてください。

```sh
./arcade run @ID@                     # 遊ぶ
./arcade exec @ID@ go test ./...      # テスト
./arcade build @ID@                   # dist/ にインストーラーを作る
```

このゲームのコードの利用条件は、[リポジトリの README](../../README.ja.md) を見てください。インストーラーに入る第三者のライセンス文は、ビルドが `THIRD_PARTY_LICENSES.txt` に集めます。
