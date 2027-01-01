# gek-arcade

[English](README.md) | 日本語 | [简体中文](README.zh-CN.md)

![GEK ARCADE。毎週日曜日に小さなゲームを 1 本。RV-8 と Reversi Overdrive が動いている筐体と、次の日曜日のゲームを待つ暗い筐体が並んでいる](docs/images/social-preview.png)

毎週日曜日に 1 本ずつ、小さなゲームを足していく「ゲームセンター」です。gek-stack（Go + Ebitengine + Kompou）でどれだけ楽に、安く、人に遊んでもらえるかを測る実験も兼ねています。結果は [SCORES](SCORES.ja.md) にあります。

## ゲーム一覧

<!-- games:start -->

| フォルダ | ゲーム | 内容 | 状態 |
| --- | --- | --- | --- |
| [001-rv-8](cabinets/001-rv-8/) | RV-8 | 小さなシンセの形をしたリバーシ。盤面がシーケンサーになっていて、置いた石がそのまま曲になる。画面の中の水辺の町では、64 の窓が石に合わせて灯る。 | 完成 |
| [002-reversi-overdrive](cabinets/002-reversi-overdrive/) | Reversi Overdrive | 演出過剰な 3D リバーシ。石は隕石のように落ち、稲妻が相手の石を裏返し、1 ゲーム 3 回分のチェーンでさらに裏返しがつながり、音楽は終盤に向けて激しくなる。強い光の点滅があるので、苦手な人は C で控えめに。 | 完成 |

<!-- games:end -->

## 遊び方

Go も Kompou も、先に入れておく必要はありません。初回だけ、決まったバージョンを `.toolchain/` にダウンロードします（約 1 GB）。システムに入っている Go や Kompou は使わず、PATH やシェルの設定も変えません。

```sh
./arcade          # macOS
.\arcade.cmd      # Windows（PowerShell でもコマンド プロンプトでも）
```

ランチャーが開いたら、↑↓ で選んで Enter で遊びます。遊んだ日時と時間は、手元の `.local/plays.jsonl` にだけ残り、どこにも送信しません。最高点などの保存データも `.local/` に入るので、インストーラーで入れた版とは別の記録になります。

### このリポジトリを使わずに遊ぶ

インストーラーは 3 種類あり、Kompou プロジェクトもそれぞれ別です。

- **ゲーム 1 本**: `./arcade build <id>` が `cabinets/<id>/installer/` から作ります。
- **全部入り**: `./arcade pack` が、ランチャーと完成したゲームすべてを 1 つのインストーラーにまとめます。定義は `launcher/installer/` にあります。プレイの記録は残しません。ゲームの保存データは、単体で入れたときと同じ場所に入ります。
- **1 つのウィンドウで遊ぶ全部入り**: `./arcade pack --webview` が、別のランチャーを `launcher/webview/installer/` から作ります。ゲームを WebAssembly にコンパイルし、ランチャーのウィンドウの中で動かします。表示には OS の WebView を使います。Windows では、10 と 11 にふつう入っている WebView2 ランタイム、macOS では標準の WebKit です。ほかのインストーラーの版より動作は遅く、コンピューターが手を考えている間、画面が少し止まることがあります。保存データの場所は上と同じです。

## 作る

| コマンド | すること |
| --- | --- |
| `setup` | 道具だけを用意する |
| `new <name>` | 次の番号のゲームを作り、着手を記録する |
| `start <id>` | 着手を記録する（`new` で作ったゲームには不要） |
| `run <id>` | ゲームを動かす |
| `build <id> [windows\|macos\|all]` | インストーラーを `cabinets/<id>/dist/` に作る |
| `finish <id>` | 完成を記録する。もう一度実行すると、未入力の値を追記できる |
| `pack [windows\|macos\|all] [--webview] [--unfinished] [--check]` | 全部入りのインストーラーを `launcher/dist/` に作る。`--webview` は、代わりに 1 つのウィンドウで遊ぶ版を作る。`--unfinished` は、完成していないゲームも入れる。`--check` は、試すためだけにゲーム 000 も入れる |
| `score` | 3 言語の `SCORES` と、README のゲーム一覧を作り直す |
| `exec <id\|tool\|launcher> <コマンド>` | 固定した go や kompou を、そのフォルダで実行する |
| `fmt <id\|tool\|launcher>` | Go のコードを、このリポジトリの書式に整える |
| `clean` | `.toolchain/` を削除する |

毎週の進め方と記録のルールは [CLAUDE.ja.md](CLAUDE.ja.md) に、比較対象の記録の形式は [metrics/baselines/README.ja.md](metrics/baselines/README.ja.md) にあります。

### 全体像

![gek-arcade のビルドシステム。道具の準備、new から score までの毎週の流れ、build の中身、全部入りのインストーラー、ランチャー](docs/images/pipeline.ja.svg)

ランチャーの作り方と内部のしくみは、[docs/launcher.ja.md](docs/launcher.ja.md) で説明しています。

### 金額の設定

このリポジトリは Public なので、金額は git に入れません。計算したいときは `metrics/config.example.json` を `metrics/config.json` にコピーして、時間単価（`hourly_rate`）、年間固定費（`annual_fixed_cost`）、固定費を割る本数（`fixed_cost_divisor`）を書いてください。金額入りのレポートは `metrics/private/SCORES.md` にできます。`metrics/config.json`、`metrics/private/`、`.local/` は手元にしかないので、必要ならバックアップしてください。

## 動作確認の状況

| OS | 状況 |
| --- | --- |
| Windows 11（x64） | 確認済み |
| Windows（ARM64） | 未検証 |
| macOS（Apple シリコン、Intel） | **未検証**。起動時間の計測にも対応していません |

## 利用条件

**このリポジトリにライセンスは付けていません。**

- コードは閲覧用に公開しています。利用、改変、再配布は許諾していません。
- 作者が配布したインストーラーでゲームを遊ぶのは自由です。
- 第三者のコードや素材には、それぞれのライセンスが適用されます。
- Pull Request は受け付けていません。感想や不具合の報告は、Issue で歓迎します。
