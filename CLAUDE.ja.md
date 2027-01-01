# gek-arcade

[English](CLAUDE.md) | 日本語 | [简体中文](CLAUDE.zh-CN.md)

Claude Code が読むのは英語版の `CLAUDE.md` です。この翻訳は、人が読むためのものです。

gek-stack（Go + Ebitengine + Kompou）で作った小さなゲームを、毎週日曜に 1 本ずつ足していくリポジトリ。目的は gek-stack の効果測定。

## 毎週の流れ

new → 制作 → build → finish → score

1. `./arcade new <name>`（Windows は `arcade.cmd`）。名前は半角の英小文字、数字、`-`。着手時刻が記録される。
2. 制作。動かすのは `./arcade run <id>`、テストは `./arcade exec <id> go test ./...`。`cabinet.json` の `description` と `controls`、ゲームの README も、3 言語で書く。
3. `./arcade build <id>`。最初のビルドは `app.json` に `upgradeCode` を書き込む。これは必ずコミットし、以後変えない。
4. `./arcade finish <id>`。下の「finish の聞き方」に従う。
5. `./arcade score`。3 言語の `SCORES` と README のゲーム一覧が更新される。

全部まとめて渡すときは `./arcade pack`。入るのは完成したゲームだけで、`--unfinished` を付けると残りも入る。`--webview` を付けると、代わりに、ゲームを WebAssembly にして 1 つのウィンドウで遊ぶランチャーを作る。新しい版を渡す前に、毎回 `launcher/app.json`（`--webview` では `launcher/webview/app.json`）の `version` を上げる。上げないと、Windows ではインストール済みの版が置き換わらない。

## 守ること

- go と kompou は必ず arcade 経由で使う（`run`、`build`、`exec`）。直接呼ぶと、システムの版が使われ、計測からも漏れる。
- 指示されたゲーム以外のフォルダは変更しない。
- ゲーム間でコードを共有しない。似たコードが要るときも、そのゲームの中に書く。
- 1 本は 1 日で終わる規模にする。終わらなければ範囲を削り、削った内容を `cut_scope` に記録する。
- `SCORES.md`、`SCORES.ja.md`、`SCORES.zh-CN.md` は手で編集しない。README の `games:start` と `games:end` の間も同じ。
- 計測値をよく見せるための調整をしない。失敗や未完成も記録に残す（未完成は `outcome=unfinished`）。`metrics/games/` の自動記録の値は書き換えない。
- 不明な値は null のままにする。0 や推測で埋めない。
- テスターの氏名など、個人情報を記録しない。
- 金額を、git に入るファイル、コミットメッセージ、Issue に書かない。置き場所は `metrics/config.json` と `metrics/private/` だけ。
- LICENSE ファイルを作らない。

## 書き方

- コードのコメントと、画面に出るメッセージは英語で書く。
- 字下げはタブではなく空白にする。Go は gofmt の書式で、タブだけを空白 4 つに置き換えた形。書き終えたら `./arcade fmt <id|tool|launcher>` で整える。gofmt や `go fmt` はタブに戻すので使わない。`go.mod` は go コマンドが書くので、タブのままでよい。
- 文書は英語（`README.md` など）を主とし、日本語（`.ja.md`）と中国語（`.zh-CN.md`）も用意する。1 つを変えたら、3 つとも同じ内容にそろえる。

## finish の聞き方

端末から `finish` を実行すると対話式で聞かれる。Claude が代わりに記録するときは、値を推測せず必ず作者に質問し、`--set` で渡す。

```sh
./arcade finish 001 --set outcome=completed --set size=S --set work_hours=3.5 --set ai_models=<モデル名> \
  --set fun=4 --set "stuck=20:音が鳴らない" --set known_bugs=0 --set cut_scope=なし
```

- 質問は 1 本あたり 5 分以内で終わる量にする。まとめて聞き、分からないものは飛ばす。
- 「ない」と分かっているものは `なし`、分からないものは指定しない（または `null`）。
- `stuck` は「解決までの分:内容」で、繰り返すと件数が増える。追記のときも、残したい分をすべて指定する。
- まだ入力していない項目は、`finish` の最後に一覧で表示される。
- 配布後に分かる値（`recipients`、`players` など）は、同じコマンドで後から追記する。完成時刻は変わらない。
- `recipients` と `installed` は、そのゲーム単体のインストーラーだけを数え、全部入りは含めない。`players` は、どちらの方法でも、そのゲームを遊んだ人をすべて数える。
- `verified_os` は、作者が実際に動かして確かめた OS だけを書く。

## 仕組み

- `arcade` / `arcade.cmd` + `tool/bootstrap.ps1`: コマンド名を確かめ、固定した Go を用意し、`tool/` をビルドして呼ぶだけ（`clean` もここで行う）。処理は `tool/`（標準ライブラリだけの Go）に書く。
- コマンドは `tool/main.go` の表にある。追加するときは、`arcade` と `bootstrap.ps1` の一覧にも名前を足す。引数の検査は `check` に書き、Kompou と gek-stack をダウンロードする前に済ませる。
- `toolchain.env`: 固定バージョンとハッシュ。指示なしに更新しない。Go を更新したら、`TEST_TELEMETRY_DIR`（Go 内部の変数。統計をリポジトリの外に書かせないために使う）がまだ効くか確かめる。
- 環境変数は `tool/internal/toolchain/env.go` で組み立てる。`arcade` と `bootstrap.ps1` にも、`tool/` をビルドするための同じ設定がある。変えるときは 3 か所をそろえる。
- 手動で記録する項目は `tool/internal/metrics/fields.go`、指標は `values.go` の表で決まる。レポートの文は `words.go` に 3 言語で書く。
- `launcher/`: 一覧と画面だけ。arcade から起動したときはソースのゲームを遊ぶ。起動と `plays.jsonl` への記録は、内部用の `arcade play <id>` がする。全部入りで入れたときは、自分の `games` フォルダにある完成品を起動し、何も記録しない。
- Kompou プロジェクトは、ゲームごとに `cabinets/<id>/installer/`、全部入り用に `launcher/installer/` と `launcher/webview/installer/` と分かれている。`upgradeCode` も別なので、すべて同時にインストールできる。`launcher/app.json` と `launcher/webview/app.json` の `upgradeCode` も変えない。
- `launcher/cmd/build` は、ゲームをソースからコンパイルし直す。ゲームのフォルダや記録には触れない。全部入りは計測の対象外。ランチャーのフォントとそのライセンス文は `launcher/fonts/` にある。変えるときは両方を差し替える。
- `launcher/webview/`: `pack --webview` のランチャー。`main.go` が glaze でウィンドウを開き、隣の `web` フォルダ（macOS では `Contents/Resources` の中）の中身を表示する。OS ごとの違いは `window_*.go` にある。ゲームは 1 本ずつフレーム（`web/play.html`）の中で動く。`web/files.js` がゲームにファイルを見せ、`saves.go` がそれを、単体で入れたゲームと同じ場所に保存する。このためにゲーム側は変えないので、ブラウザにない機能を使うゲームは、こちらでも動作を確かめる。
- `cabinets/000-template-check/`: template のままの動作確認用。集計しない。
- `tool/` や `launcher/` を変えたら、`./arcade exec tool go test ./...` と `./arcade exec launcher go test ./...` を通す。
- `docs/images/pipeline*.svg` は、ビルドシステムの全体図。流れを変えたら、3 つとも更新する。
- `docs/launcher*.md` と `docs/images/launcher-*.svg` は、ランチャーの作り方と動きの説明。ランチャーや `launcher/cmd/build` を変えたら、こちらも合わせて直す。
- `tool/bootstrap.ps1` は ASCII だけで書く（Windows PowerShell 5.1 が文字化けするため）。
