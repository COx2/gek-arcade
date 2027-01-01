# Reversi Overdrive

[English](README.md) | 日本語 | [简体中文](README.zh-CN.md)

演出過剰な 3D リバーシ。描画には [Tetra3D](https://github.com/SolarLune/tetra3d) を使っています。

> **注意:** 強い光の点滅と画面の揺れがあります。C キーを押すと、それらを抑える CALM モードになります。

- 石は 1 つずつ、隕石のように空から落ちてきます。そこから稲妻が飛び、コンボを重ねながら相手の石を裏返します。
- 角を取ると、スローモーションと光の柱が入り、カメラが盤面の周りを飛び回ります。
- 盤面が埋まるほど OVERDRIVE が上がり、音楽に加わる楽器も増えます。
- 最後は石が飛んで 2 本の塔になり、数えられます。低いほうの塔は爆発します。

| キー、マウス | すること |
| --- | --- |
| マウス、または矢印と Enter | メニューを選ぶ、石を置く |
| マウスのボタン、スペース、Enter を押し続ける | 早送り |
| C | CALM モード。光の点滅と揺れを抑える |
| M | 音楽を鳴らす、止める |
| F | 全画面を切り替える |
| Esc | タイトルに戻る |

リポジトリのルートで、次のコマンドを使います。Windows では `./arcade` を `.\arcade.cmd` に読み替えてください。

```sh
./arcade run 002-reversi-overdrive                     # 遊ぶ
./arcade exec 002-reversi-overdrive go test ./...      # テスト
./arcade build 002-reversi-overdrive                   # dist/ にインストーラーを作る
```

このゲームのコードの利用条件は、[リポジトリの README](../../README.ja.md) を見てください。インストーラーに入る第三者のライセンス文は、ビルドが `THIRD_PARTY_LICENSES.txt` に集めます。
